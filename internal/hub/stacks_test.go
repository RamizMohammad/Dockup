package hub

import (
	"reflect"
	"testing"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

func TestAdoptSource(t *testing.T) {
	st := runner.RunningStack{Name: "blog", WorkingDir: "/opt/blog",
		ConfigFiles: []string{"/opt/blog/compose.yaml", "/opt/blog/compose.prod.yaml"}, EnvFiles: []string{"/opt/blog/.env"}}
	src := adoptSource(st)
	if src.Kind != "path" || src.Path != "/opt/blog/compose.yaml" || src.ProjectDir != "" ||
		!reflect.DeepEqual(src.MoreCompose, []string{"/opt/blog/compose.prod.yaml"}) {
		t.Fatalf("source = %+v", src)
	}
	if ef := adoptEnvFile(st); ef != "" {
		t.Errorf("the project folder's .env is read by compose itself, got env file %q", ef)
	}
	st = runner.RunningStack{Name: "shop", WorkingDir: "/srv/shop", ConfigFiles: []string{"/srv/shop/deploy/compose.yml"}, EnvFiles: []string{"/etc/shop.env"}}
	if src = adoptSource(st); src.ProjectDir != "/srv/shop" {
		t.Errorf("project folder not kept: %+v", src)
	}
	if ef := adoptEnvFile(st); ef != "/etc/shop.env" {
		t.Errorf("env file = %q", ef)
	}
}

func TestValidDockerfile(t *testing.T) {
	for _, bad := range []struct{ ctx, df string }{{"../x", ""}, {"/abs", ""}, {"", "../Dockerfile"}} {
		d := dockerfileFor(bad.ctx, bad.df)
		if validDockerfile(d) == nil {
			t.Errorf("context %q dockerfile %q accepted", bad.ctx, bad.df)
		}
	}
	d := dockerfileFor("./web/", "Dockerfile.prod")
	if err := validDockerfile(d); err != nil || d.Context != "web" {
		t.Errorf("valid settings refused or not cleaned: %v %+v", err, d)
	}
}

func dockerfileFor(ctx, df string) *store.Dockerfile {
	return &store.Dockerfile{Enabled: true, Context: ctx, Dockerfile: df}
}
