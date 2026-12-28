// Package registry signs in to Docker registries for deploys: it checks a
// registry host, gets a short-lived Amazon ECR password from an access key
// and tests a login against a registry's v2 API. Deploys themselves log in
// through a docker client config the runner writes for each run.
package registry

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Providers are the kinds of registry a credential can be.
var Providers = map[string]string{"dockerhub": "Docker Hub", "ghcr": "GitHub Container Registry", "ecr": "Amazon ECR", "generic": "Registry"}

// DockerHubKey is the name the docker client files Docker Hub logins under.
const DockerHubKey = "https://index.docker.io/v1/"

var ecrHost = regexp.MustCompile(`^[0-9]{12}\.dkr\.ecr(-fips)?\.([a-z0-9-]+)\.amazonaws\.com(\.cn)?$`)
var hostRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?(:[0-9]{1,5})?$`)

// Host checks a registry address and returns its host (with a port, if
// one was given) and, for ECR, the region it is in.
func Host(provider, host, region string) (string, string, error) {
	host = strings.TrimSpace(host)
	host = strings.TrimPrefix(strings.TrimPrefix(host, "https://"), "http://")
	host = strings.ToLower(strings.TrimRight(host, "/"))
	switch provider {
	case "dockerhub":
		return "docker.io", "", nil
	case "ghcr":
		return "ghcr.io", "", nil
	case "ecr":
		m := ecrHost.FindStringSubmatch(host)
		if m == nil {
			return "", "", errors.New("the ECR registry looks like 123456789012.dkr.ecr.eu-west-1.amazonaws.com")
		}
		if r := strings.TrimSpace(region); r != "" && r != m[2] {
			return "", "", fmt.Errorf("the registry is in %s, not %s", m[2], r)
		}
		return host, m[2], nil
	case "generic":
		if host == "" || strings.ContainsAny(host, "/@ ?#") || !hostRe.MatchString(host) {
			return "", "", errors.New("enter the registry host, like registry.example.com or registry.example.com:5000, with no path")
		}
		if host == "docker.io" || host == "index.docker.io" || host == "registry-1.docker.io" {
			return "", "", errors.New("for Docker Hub, pick Docker Hub")
		}
		return host, "", nil
	}
	return "", "", errors.New("the registry must be Docker Hub, GitHub, Amazon ECR or another registry")
}

// Key is the name a login is filed under in a docker client config.
func Key(host string) string {
	if host == "docker.io" {
		return DockerHubKey
	}
	return host
}

var client = &http.Client{Timeout: 20 * time.Second}

// ECRLogin trades an AWS access key for a registry password, which Amazon
// ECR gives for 12 hours. The user name is always AWS.
func ECRLogin(ctx context.Context, accessKey, secretKey, region string) (string, string, time.Time, error) {
	domain := "amazonaws.com"
	if strings.HasPrefix(region, "cn-") {
		domain = "amazonaws.com.cn"
	}
	host := "api.ecr." + region + "." + domain
	body := []byte("{}")
	now := time.Now().UTC()
	amzDate, day := now.Format("20060102T150405Z"), now.Format("20060102")
	target := "AmazonEC2ContainerRegistry_V20150921.GetAuthorizationToken"
	sum := sha256.Sum256(body)
	bodyHash := hex.EncodeToString(sum[:])
	signed := "content-type;host;x-amz-date;x-amz-target"
	canon := "POST\n/\n\ncontent-type:application/x-amz-json-1.1\nhost:" + host + "\nx-amz-date:" + amzDate + "\nx-amz-target:" + target + "\n\n" + signed + "\n" + bodyHash
	scope := day + "/" + region + "/ecr/aws4_request"
	cs := sha256.Sum256([]byte(canon))
	sts := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(cs[:])
	k := mac([]byte("AWS4"+secretKey), day)
	k = mac(k, region)
	k = mac(k, "ecr")
	k = mac(k, "aws4_request")
	sig := hex.EncodeToString(mac(k, sts))
	req, err := http.NewRequestWithContext(ctx, "POST", "https://"+host+"/", strings.NewReader(string(body)))
	if err != nil {
		return "", "", time.Time{}, err
	}
	req.Header.Set("Content-Type", "application/x-amz-json-1.1")
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Target", target)
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+accessKey+"/"+scope+", SignedHeaders="+signed+", Signature="+sig)
	resp, err := client.Do(req)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("Amazon ECR: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if resp.StatusCode != 200 {
		var e struct {
			Type    string `json:"__type"`
			Message string `json:"message"`
			Msg     string `json:"Message"`
		}
		json.Unmarshal(raw, &e)
		msg := strings.TrimSpace(e.Message + e.Msg)
		if msg == "" {
			msg = resp.Status
		}
		if t := e.Type[strings.LastIndex(e.Type, "#")+1:]; t != "" {
			msg = t + ": " + msg
		}
		return "", "", time.Time{}, fmt.Errorf("Amazon ECR answered %d: %s (the key needs ecr:GetAuthorizationToken, and pull rights on the repositories)", resp.StatusCode, msg)
	}
	var out struct {
		Data []struct {
			Token     string  `json:"authorizationToken"`
			ExpiresAt float64 `json:"expiresAt"`
		} `json:"authorizationData"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Data) == 0 {
		return "", "", time.Time{}, errors.New("Amazon ECR sent no login")
	}
	dec, err := base64.StdEncoding.DecodeString(out.Data[0].Token)
	user, pass, ok := strings.Cut(string(dec), ":")
	if err != nil || !ok {
		return "", "", time.Time{}, errors.New("Amazon ECR sent a login Dockup cannot read")
	}
	exp := time.Unix(int64(out.Data[0].ExpiresAt), 0)
	if out.Data[0].ExpiresAt == 0 {
		exp = time.Now().Add(12 * time.Hour)
	}
	return user, pass, exp, nil
}

func mac(key []byte, v string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(v))
	return m.Sum(nil)
}

// Check signs in to a registry's v2 API the way the docker client does,
// so a wrong user name or password shows before a deploy needs it.
func Check(ctx context.Context, host, user, pass string) error {
	api := host
	if host == "docker.io" {
		api = "registry-1.docker.io"
	}
	ping := "https://" + api + "/v2/"
	req, err := http.NewRequestWithContext(ctx, "GET", ping, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return fmt.Errorf("%s did not answer from the hub (a registry only your servers can reach can still work for deploys)", api)
		}
		return fmt.Errorf("cannot reach %s from the hub: %v", api, err)
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
	if resp.StatusCode == 200 {
		return nil // open to anyone: the login is only needed for pushes or private images
	}
	if resp.StatusCode != 401 {
		return fmt.Errorf("%s answered %s: is it a Docker registry?", api, resp.Status)
	}
	scheme, params := challenge(resp.Header.Get("Www-Authenticate"))
	var check *http.Request
	switch scheme {
	case "basic":
		check, err = http.NewRequestWithContext(ctx, "GET", ping, nil)
	case "bearer":
		realm, perr := url.Parse(params["realm"])
		if perr != nil || realm.Scheme != "https" || realm.Host == "" {
			return fmt.Errorf("%s sent a sign-in address Dockup cannot use", api)
		}
		q := realm.Query()
		if s := params["service"]; s != "" {
			q.Set("service", s)
		}
		q.Set("account", user)
		realm.RawQuery = q.Encode()
		check, err = http.NewRequestWithContext(ctx, "GET", realm.String(), nil)
	default:
		return fmt.Errorf("%s asks for a sign-in Dockup does not know", api)
	}
	if err != nil {
		return err
	}
	check.SetBasicAuth(user, pass)
	resp, err = client.Do(check)
	if err != nil {
		return fmt.Errorf("cannot reach the sign-in of %s: %v", api, err)
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
	switch {
	case resp.StatusCode == 200:
		return nil
	case resp.StatusCode == 401 || resp.StatusCode == 403:
		return errors.New("the registry turned the login down: check the user name and the password or token")
	}
	return fmt.Errorf("the sign-in of %s answered %s", api, resp.Status)
}

// challenge reads a WWW-Authenticate header: its scheme and parameters.
func challenge(h string) (string, map[string]string) {
	scheme, rest, _ := strings.Cut(strings.TrimSpace(h), " ")
	out := map[string]string{}
	for rest != "" {
		rest = strings.TrimLeft(rest, " ,")
		k, v, ok := strings.Cut(rest, "=")
		if !ok {
			break
		}
		k = strings.ToLower(strings.TrimSpace(k))
		if strings.HasPrefix(v, `"`) {
			end := strings.Index(v[1:], `"`)
			if end < 0 {
				out[k], rest = v[1:], ""
				break
			}
			out[k], rest = v[1:end+1], v[end+2:]
		} else {
			val, r, _ := strings.Cut(v, ",")
			out[k], rest = strings.TrimSpace(val), r
		}
	}
	return strings.ToLower(scheme), out
}
