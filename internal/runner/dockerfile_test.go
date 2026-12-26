package runner

import (
	"strings"
	"testing"
)

func TestDockerfileCompose(t *testing.T) {
	got := DockerfileSpec{Port: 3000, Publish: 8080, Env: true}.Compose()
	for _, want := range []string{"  app:\n", "      context: .\n", "      dockerfile: Dockerfile\n", "      - \"8080:3000\"\n",
		"      - ${" + DockerfileEnvVar + "}\n", "    restart: unless-stopped\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("compose lacks %q:\n%s", want, got)
		}
	}
	bare := DockerfileSpec{Context: "web", Dockerfile: "Dockerfile.prod", Service: "api", Restart: "always"}.Compose()
	if strings.Contains(bare, "ports:") || strings.Contains(bare, "env_file:") {
		t.Errorf("no port and no env should publish nothing and load no env file:\n%s", bare)
	}
	if !strings.Contains(bare, "  api:\n") || !strings.Contains(bare, "context: web\n") || !strings.Contains(bare, "restart: always\n") {
		t.Errorf("fields not used:\n%s", bare)
	}
	if q := yq("my app"); q != `"my app"` {
		t.Errorf("yq(%q) = %s", "my app", q)
	}
}

func TestIsDockerfile(t *testing.T) {
	for p, want := range map[string]bool{"Dockerfile": true, "web/Dockerfile.prod": true, "api.Dockerfile": true, "Containerfile": true,
		"compose.yaml": false, "docs/dockerfile.md": false} {
		if IsDockerfile(p) != want {
			t.Errorf("IsDockerfile(%q) = %v", p, !want)
		}
	}
}

func TestAdoptProblem(t *testing.T) {
	ok := RunningStack{Name: "blog", WorkingDir: "/opt/blog", ConfigFiles: []string{"/opt/blog/compose.yaml"}}
	if m := adoptProblem(ok); m != "" {
		t.Errorf("adoptable stack refused: %s", m)
	}
	for _, s := range []RunningStack{
		{Name: "x", Self: true, WorkingDir: "/opt/x", ConfigFiles: []string{"/opt/x/compose.yaml"}},
		{Name: "x", WorkingDir: "/opt/x"},
		{Name: "x", WorkingDir: "/opt/x", ConfigFiles: []string{"-"}},
	} {
		if adoptProblem(s) == "" {
			t.Errorf("stack %+v should not be adoptable", s)
		}
	}
}
