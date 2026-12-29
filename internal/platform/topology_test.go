package platform

import (
	"strings"
	"testing"
)

func TestTopology(t *testing.T) {
	b := make([]byte, 96)
	for i := 0; i < 3; i++ {
		b[i*32] = 32
	}
	b[79] = 1
	b[80] = 1
	b[82] = 1
	if v := ParseSets(b); !strings.Contains(v, "2 cores / 3 threads") || !strings.Contains(v, "2 efficiency classes") {
		t.Fatal(v)
	}
	if !strings.Contains(ParseSets(b[:78]), "Invalid") {
		t.Fatal("truncated record")
	}
}
