package timing

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"
)

type fake struct {
	active, fail  uint32
	start, end, n int
	cancel        context.CancelFunc
	bad, broken   bool
}

func (f *fake) Begin(p uint32) error {
	if p == f.fail {
		return errors.New("declined")
	}
	if f.active != 0 {
		panic("nested period")
	}
	f.active = p
	f.start++
	return nil
}
func (f *fake) End(p uint32) error {
	if f.active != p {
		panic("incorrect release")
	}
	f.active = 0
	f.end++
	if f.broken {
		return errors.New("release")
	}
	return nil
}
func (f *fake) Wait() float64 {
	f.n++
	if f.active != 0 && f.cancel != nil {
		f.cancel()
	}
	if f.active != 0 && f.bad {
		return math.NaN()
	}
	return map[uint32]float64{0: 9, 1: 0.1, 2: 1.07, 4: 2.1}[f.active]
}
func TestTiming(t *testing.T) {
	if !reflect.DeepEqual(Candidates(2, 10), []uint32{0, 2, 4}) {
		t.Fatal("unsupported period")
	}
	f := new(fake)
	r, e := Run(context.Background(), f, 1, 10, nil)
	if e != nil || r.Best != 2 || f.start != 3*Rounds || f.start != f.end || r.Rows[0].Samples != 96 || r.Rows[2].P95 != 1.07 {
		t.Fatal(r, e, f)
	}
	r.Rows[0].Error95 = 0.10
	if choose(r.Rows) != 0 {
		t.Fatal("missing default preference")
	}
	r.Rows[0].Error95 = 1
	r.Rows[3].Error95 = .09
	if choose(r.Rows) != 4 {
		t.Fatal("missing conservative tie break")
	}
	f.fail = 2
	r, e = Run(context.Background(), f, 1, 2, nil)
	if e != nil || r.Best != 1 || f.end != f.start {
		t.Fatal(r, e)
	}
	if _, e = Run(context.Background(), f, 2, 2, nil); e == nil {
		t.Fatal("no valid alternatives")
	}
}
func TestAbort(t *testing.T) {
	for _, f := range []*fake{{bad: true}, {broken: true}, {}} {
		ctx, cancel := context.WithCancel(context.Background())
		if !f.bad && !f.broken {
			f.cancel = cancel
		}
		_, err := Run(ctx, f, 1, 4, nil)
		cancel()
		if f.broken && !errors.Is(err, ErrRelease) {
			t.Fatal("lost timer cleanup failure")
		}
		if err == nil || f.start != 1 || f.end != 1 || f.active != 0 {
			t.Fatal(err, f)
		}
	}
}
