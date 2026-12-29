package profiles

import (
	"nvme/internal/engine"
	"strings"
	"testing"
)

func TestImport(t *testing.T) {
	for _, s := range []string{`{"Version":1,"Name":"a","IDs":["game"],"Command":"test"}`, `{"Version":1,"Name":"x","IDs":["game","game"]}`, `{"Version":2,"Name":"a","IDs":["game"]}`, `{"Version":1,"Name":"a","IDs":["machine"]}`, `{"Version":1,"Name":"a","IDs":["game"]}{}`} {
		if _, e := Parse([]byte(s)); e == nil {
			t.Fatal(s)
		}
	}
	if _, e := Parse([]byte(`{"Version":1,"Name":"游戏","IDs":["glass","history"]}`)); e != nil {
		t.Fatal(e)
	}
}
func TestPresetsDistinct(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Presets {
		k := strings.Join(p.IDs, ",")
		if engine.Validate(p.IDs) != nil || seen[k] {
			t.Fatal(p.ID)
		}
		seen[k] = true
		for _, id := range p.IDs {
			i := engine.Lookup(id)
			if i.Trial || i.Group == "Network" {
				t.Fatal(id)
			}
		}
	}
}
