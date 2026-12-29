// Package timing compares one-millisecond waits in the requesting process.
package timing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
)

var ErrRelease = errors.New("timer release failed, close NVME before retrying")

const Rounds = 4
const Samples = 24

type Clock interface {
	Begin(ms uint32) error
	End(ms uint32) error
	Wait() float64
}

type Row struct {
	Period               uint32
	Median, P95, Error95 float64
	Samples              int
	Issue                string
}
type Result struct {
	Rows []Row
	Best uint32
}

func Name(period uint32) string {
	if period == 0 {
		return "Default"
	}
	return fmt.Sprintf("%d ms", period)
}
func Candidates(min, max uint32) []uint32 {
	out := []uint32{0}
	if min < 1 || max < min {
		return out
	}
	for _, p := range []uint32{1, 2, 4} {
		if p >= min && p <= max {
			out = append(out, p)
		}
	}
	return out
}
func measure(ctx context.Context, c Clock, p uint32, dst *[]float64) (issue string, err error) {
	if p > 0 {
		if e := c.Begin(p); e != nil {
			return e.Error(), nil
		}
		defer func() {
			if e := c.End(p); e != nil {
				err = fmt.Errorf("%w (%v)", ErrRelease, e)
			}
		}()
	}
	for n := -3; n < Samples; n++ {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		v := c.Wait()
		if v <= 0 || math.IsInf(v, 0) || math.IsNaN(v) {
			return "", errors.New("invalid clock reading")
		}
		if n >= 0 {
			*dst = append(*dst, v)
		}
	}
	return "", nil
}
func percentile(a []float64, percent int) float64 {
	sort.Float64s(a)
	return a[(len(a)*percent+99)/100-1]
}

// Prefer no request, then the coarsest period within 50 microseconds of
// the lowest 95th percentile absolute error. Never reward early returns.
func choose(rows []Row) uint32 {
	best := math.Inf(1)
	for _, r := range rows {
		if r.Issue == "" && r.Samples == Rounds*Samples {
			best = math.Min(best, r.Error95)
		}
	}
	var p uint32
	for _, r := range rows {
		if r.Issue != "" || r.Samples != Rounds*Samples || r.Error95 > best+0.05 {
			continue
		}
		if r.Period == 0 {
			return 0
		}
		p = max(r.Period, p)
	}
	return p
}
func Run(ctx context.Context, c Clock, minPeriod, maxPeriod uint32, progress func(done, total int)) (Result, error) {
	periods := Candidates(minPeriod, maxPeriod)
	if len(periods) < 2 {
		return Result{}, errors.New("Windows did not report any supported 1–4 ms requests")
	}
	var result Result
	observed := make([][]float64, len(periods))
	for _, p := range periods {
		result.Rows = append(result.Rows, Row{Period: p})
	}
	// Rotate the order so each period has a turn at the beginning and end.
	for r := 0; r < Rounds; r++ {
		for j := range periods {
			if ctx.Err() != nil {
				return Result{}, ctx.Err()
			}
			i := (j + r) % len(periods)
			row := &result.Rows[i]
			if row.Issue == "" {
				issue, err := measure(ctx, c, row.Period, &observed[i])
				if err != nil {
					return Result{}, err
				}
				row.Issue = issue
			}
			if progress != nil {
				progress(r*len(periods)+j+1, Rounds*len(periods))
			}
		}
	}
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	complete := 0
	for i, v := range observed {
		row := &result.Rows[i]
		if row.Issue != "" {
			continue
		}
		complete++
		row.Samples = len(v)
		row.Median = percentile(v, 50)
		row.P95 = percentile(v, 95)
		for j, x := range v {
			v[j] = math.Abs(x - 1)
		}
		row.Error95 = percentile(v, 95)
	}
	if complete < 2 {
		return result, errors.New("Windows rejected the timer requests. No comparison available.")
	}
	result.Best = choose(result.Rows)
	return result, nil
}
