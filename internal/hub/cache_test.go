package hub

import (
	"testing"

	"github.com/RamizMohammad/dockup/internal/store"
)

func TestBuildCacheChoice(t *testing.T) {
	cases := []struct {
		cache   string
		project bool
		want    bool
	}{
		{"", false, false}, {"", true, true},
		{"off", false, true}, {"off", true, true},
		{"on", false, false}, {"on", true, false},
	}
	for _, c := range cases {
		if got := buildNoCache(store.Build{Cache: c.cache}, store.Project{NoCache: c.project}); got != c.want {
			t.Errorf("cache %q, project no-cache %v: got %v, want %v", c.cache, c.project, got, c.want)
		}
	}
}
