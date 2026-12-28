package repocfg

import (
	"strings"
	"testing"
)

func TestBlankTemplateChangesNothing(t *testing.T) {
	text, fields := Render(&Values{Blank: true})
	if len(fields) < 40 {
		t.Fatalf("only %d fields", len(fields))
	}
	f, err := Parse(text)
	if err != nil {
		t.Fatalf("blank template does not read back: %v\n%s", err, text)
	}
	if s := f.Sets(); len(s) != 0 {
		t.Fatalf("blank template sets %v", s)
	}
	if k := f.Project.Keys(); len(k) != 0 {
		t.Fatalf("blank template sets project keys %v", k)
	}
}

func TestTemplateRoundTrip(t *testing.T) {
	on, port := true, 8080
	v := &Values{Compose: "deploy/compose.yaml", Profiles: []string{"web", "worker"},
		Triggers:  &Triggers{On: "tags", Tags: List{"v*"}, Ignore: List{"docs/**", "*.md"}},
		HealthURL: "http://web:3000/healthz", HealthTimeout: 90, PreHook: "./migrate.sh\necho done", Timeout: 45, Rollback: true,
		Name: "shop: main", Server: "prod", Kind: "git", Repo: "git@github.com:acme/shop.git", Branch: "1.0", Credential: "deploy key",
		EnvNames: []string{"DATABASE_URL", "LOG_LEVEL"},
		Params:   []Param{{Name: "VERSION", Default: "latest", Choices: List{"latest", "stable"}}},
		Alerts:   []Alert{{Kind: "telegram", Enabled: &on, Events: List{"failed"}, Credentials: List{"ops bot"}}},
		Balancer: &Balancer{Enabled: &on, Port: &port}}
	text, _ := Render(v)
	f, err := Parse(text)
	if err != nil {
		t.Fatalf("template does not read back: %v\n%s", err, text)
	}
	if *f.Compose != v.Compose || strings.Join(*f.Profiles, ",") != "web,worker" || *f.Health.URL != v.HealthURL || *f.Health.Timeout != 90 {
		t.Fatalf("deploy keys: %s", text)
	}
	if f.Triggers == nil || f.Triggers.On != "tags" || strings.Join(f.Triggers.Ignore, ",") != "docs/**,*.md" {
		t.Fatalf("triggers: %+v", f.Triggers)
	}
	if *f.Hooks.Pre != v.PreHook || *f.Timeout != 45 || !*f.Rollback {
		t.Fatalf("hooks, timeout or rollback: %s", text)
	}
	p := f.Project
	if p == nil || *p.Name != v.Name || *p.Server != "prod" || *p.Source.Repo != v.Repo || *p.Source.Branch != "1.0" || *p.Source.Credential != "deploy key" {
		t.Fatalf("project: %s", text)
	}
	if p.Env == nil || len(*p.Env) != 2 || (*p.Env)[0].Name != "DATABASE_URL" || (*p.Env)[0].Set {
		t.Fatalf("env names: %+v", p.Env)
	}
	if ps := *p.Params; len(ps) != 1 || ps[0].Name != "VERSION" || strings.Join(ps[0].Choices, ",") != "latest,stable" {
		t.Fatalf("params: %+v", ps)
	}
	if as := *p.Alerts; len(as) != 1 || as[0].Credentials[0] != "ops bot" || !*as[0].Enabled {
		t.Fatalf("alerts: %+v", as)
	}
	if lb := p.LoadBalancer; !*lb.Enabled || *lb.Port != 8080 {
		t.Fatalf("load balancer: %+v", lb)
	}
}

func TestDockupFolderComesFirst(t *testing.T) {
	if Names[0] != ".dockup/dockup.yml" || !IsName(".dockup/dockup.yml") || !IsName("dockup.yml") {
		t.Fatalf("names: %v", Names)
	}
}

func TestEnvValues(t *testing.T) {
	f, err := Parse([]byte("project:\n  env:\n    A:\n    B: \"\"\n    C: x\n"))
	if err != nil {
		t.Fatal(err)
	}
	e := *f.Project.Env
	if e[0].Set || !e[1].Set || e[1].Value != "" || e[2].Value != "x" {
		t.Fatalf("env: %+v", e)
	}
	if _, err := Parse([]byte("project:\n  env:\n    A: 1\n    A: 2\n")); err == nil {
		t.Fatal("a name listed twice was accepted")
	}
}
