package platform

import (
	"nvme/internal/engine"
	"testing"
)

func TestGraphicsField(t *testing.T) {
	for _, raw := range []string{"", "Other=1;", "Other=1", "Other=1;VRROptimizeEnable=0;Extra=0;"} {
		before, next, e := dxEdit(raw, "VRROptimizeEnable", "1")
		if e != nil {
			t.Fatal(e)
		}
		after, original, e := dxEdit(next, "VRROptimizeEnable", before)
		if e != nil || after != "1" || original != raw {
			t.Fatal(raw, next, original, e)
		}
	}
	if _, _, e := dxEdit("VRR=1;vrr=0;", "VRR", engine.Missing); e == nil {
		t.Fatal("ambiguous fields")
	}
	_, val, _ := dxEdit("a=1;VRR=0;", "VRR", "1")
	_, val, _ = dxEdit(val+"new=3;", "VRR", "0")
	if val != "a=1;VRR=0;new=3;" {
		t.Fatal(val)
	}
}
func TestShortcutPreservesBits(t *testing.T) {
	before, new, e := shortcutEdit("511", "0")
	if e != nil || before != "1" || new != "507" {
		t.Fatal(before, new, e)
	}
	after, old, e := shortcutEdit(new, before)
	if e != nil || after != "0" || old != "511" {
		t.Fatal(after, old, e)
	}
}
