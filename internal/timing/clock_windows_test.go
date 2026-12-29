package timing

import (
	"context"
	"os"
	"testing"
)

func TestLocalClock(t *testing.T) {
	if os.Getenv("NVME_FIXTURE") != "1" {
		t.Skip()
	}
	c, e := Open()
	if e != nil {
		t.Fatal(e)
	}
	t.Log("reported period in milliseconds", Snapshot(), "minimum request", c.Min)
	r, e := Run(context.Background(), c, c.Min, c.Max, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, row := range r.Rows {
		t.Log(row)
	}
	if r.Best != 0 {
		if e = c.Begin(r.Best); e != nil {
			t.Fatal(e)
		}
		if e = c.End(r.Best); e != nil {
			t.Fatal(e)
		}
	}
}
