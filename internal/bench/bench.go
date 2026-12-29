// Package bench analyzes a single application and swap chain at a time.
package bench

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Run struct {
	App, Plan, Driver, Display, Notes, Group, When string
	N, Skipped, Missed, Long, Cap                  int
	Duration, Average, Low, Median, P95, P99       float64
	Plot                                           []float64
	// Pre-1.4.1 captures only stored Missed and used the exact budget.
	// A non-nil StrictMissed distinguishes the two-count format even
	// when the exact count is zero.
	StrictMissed *int `json:",omitempty"`
}

// CapTolerance ignores normal frame pacing jitter around a frame cap.
const CapTolerance = 1.10

// Matched reports whether two runs share the conditions needed to compare them.
func Matched(a, b Run) bool {
	if a.N <= 0 || b.N <= 0 || a.Duration <= 0 || b.Duration <= 0 {
		return false
	}
	for _, v := range []string{a.App, a.Display, a.Driver} {
		switch strings.TrimSpace(v) {
		case "", "Application unknown", "Unavailable", "Reading…", "Unknown":
			return false
		}
	}
	return a.App == b.App && a.Cap == b.Cap && a.Driver == b.Driver && a.Display == b.Display && a.Notes == b.Notes && max(a.Duration, b.Duration) <= min(a.Duration, b.Duration)*1.05
}

func Analyze(reader io.Reader, cap int) (Run, error) {
	var r Run
	r.Cap = cap
	if cap > 0 {
		r.StrictMissed = new(int)
	}
	r.When = time.Now().Format("2006-01-02 15:04")
	f := csv.NewReader(reader)
	f.TrimLeadingSpace = true
	h, e := f.Read()
	if e != nil {
		return r, e
	}
	field := map[string]int{}
	for n, k := range h {
		field[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(k, "\ufeff")))] = n
	}
	ix, ok := field["msbetweenpresents"]
	if !ok {
		ix, ok = field["frametime"]
	}
	if !ok {
		return r, errors.New("expected PresentMon MsBetweenPresents or FrameTime (ms)")
	}
	var frames []float64
	var stream string
	for {
		row, e := f.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return r, e
		}
		v, e := strconv.ParseFloat(strings.TrimSpace(row[ix]), 64)
		if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			r.Skipped++
			continue
		}
		col := func(k string) string {
			if n, ok := field[k]; ok {
				return row[n]
			}
			return ""
		}
		identity := col("application") + "|" + col("processid") + "|" + col("swapchainaddress")
		if stream != "" && identity != stream {
			return r, errors.New("mixed processes or swap chains • export one stream per run")
		}
		stream = identity
		r.App = col("application")
		if len(frames) >= 2000000 {
			return r, errors.New("limit is two million frames per run")
		}
		frames = append(frames, v)
		r.Duration += v
		if cap > 0 && v > 1000/float64(cap) {
			*r.StrictMissed++
			if v > CapTolerance*1000/float64(cap) {
				r.Missed++
			}
		}
		if v > 16.667 {
			r.Long++
		}
	}
	r.N = len(frames)
	if r.N < 100 || math.IsInf(r.Duration, 0) {
		return r, errors.New("need at least 100 valid frame intervals")
	}
	if r.App == "" {
		r.App = "Application unknown"
	}
	step := (r.N + 199) / 200
	for j := 0; j < r.N; j += step {
		peak := 0.
		for _, v := range frames[j:min(j+step, r.N)] {
			peak = max(peak, v)
		}
		r.Plot = append(r.Plot, peak)
	}
	sort.Float64s(frames)
	p := func(percent int) float64 { return frames[(percent*r.N+99)/100-1] }
	r.Median = p(50)
	r.P95 = p(95)
	r.P99 = p(99)
	r.Average = 1000 * float64(r.N) / r.Duration
	r.Duration /= 1000
	count := (r.N + 99) / 100
	sum := 0.
	for _, v := range frames[r.N-count:] {
		sum += v
	}
	r.Low = 1000 * float64(count) / sum
	if math.IsInf(r.Average, 0) || math.IsInf(r.Low, 0) {
		return r, errors.New("invalid interval scale")
	}
	return r, nil
}
func (r Run) BudgetLabel() string {
	if r.Cap <= 0 {
		return "Uncapped"
	}
	if r.StrictMissed == nil {
		return fmt.Sprintf("%d FPS  •  %d over budget (legacy)", r.Cap, r.Missed)
	}
	return fmt.Sprintf("%d FPS  •  %d over budget  •  %d over by >10%%", r.Cap, *r.StrictMissed, r.Missed)
}
func Compare(a, b Run) string {
	if !Matched(a, b) {
		return "Inconclusive • check game, cap, driver, display, notes and duration."
	}
	return fmt.Sprintf("B vs A    •    %+.1f FPS    •    %+.1f FPS at 1%% low    •    %+.2f ms p99", b.Average-a.Average, b.Low-a.Low, b.P99-a.P99)
}
func Verdict(runs []Run) string {
	var first Run
	var prior string
	var longest, shortest float64
	buckets := map[string][]Run{}
	for _, r := range runs {
		if r.Group != "A" && r.Group != "B" {
			continue
		}
		if first.N == 0 {
			first = r
			shortest = r.Duration
		}
		longest = max(longest, r.Duration)
		shortest = min(shortest, r.Duration)
		if prior == r.Group {
			return "Inconclusive • alternate A and B captures."
		}
		prior = r.Group
		if !Matched(first, r) || longest > shortest*1.05 {
			return "Inconclusive • workload, hardware, notes or duration changed."
		}
		g := buckets[r.Group]
		if len(g) > 0 && g[0].Plan != r.Plan {
			return "Inconclusive • different plans in one group."
		}
		buckets[r.Group] = append(g, r)
	}
	a, b := buckets["A"], buckets["B"]
	if len(a) < 3 || len(a) != len(b) {
		return "Inconclusive • use at least three matched pairs, alternating A and B."
	}
	ranges := func(rr []Run, metric func(Run) float64) (float64, float64) {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, r := range rr {
			x := metric(r)
			lo = min(lo, x)
			hi = max(hi, x)
		}
		return lo, hi
	}
	sep := func(metric func(Run) float64) int {
		al, ah := ranges(a, metric)
		bl, bh := ranges(b, metric)
		if al > bh {
			return 1
		}
		if bl > ah {
			return -1
		}
		return 0
	}
	fps := sep(func(r Run) float64 { return r.Average })
	low := sep(func(r Run) float64 { return r.Low })
	tail := sep(func(r Run) float64 { return -r.P99 })
	if low == 1 && tail == 1 && fps >= 0 {
		return "A has stronger 1% lows and lower p99 across matched runs."
	}
	if low == -1 && tail == -1 && fps <= 0 {
		return "B has stronger 1% lows and lower p99 across matched runs."
	}
	return "Inconclusive • run ranges overlap or metrics disagree."
}

// Spread reports observed ranges. It does not estimate a confidence interval.
func Spread(runs []Run, group string) string {
	var n int
	var lo, hi [3]float64
	for _, r := range runs {
		if r.Group != group || r.N == 0 {
			continue
		}
		for j, x := range []float64{r.Average, r.Low, r.P99} {
			if n == 0 {
				lo[j], hi[j] = x, x
			}
			lo[j] = min(lo[j], x)
			hi[j] = max(hi[j], x)
		}
		n++
	}
	if n < 2 {
		return ""
	}
	return fmt.Sprintf("%s   /   %d runs   •   %.1f–%.1f FPS average   •   %.1f–%.1f FPS at 1%% low   •   %.2f–%.2f ms p99", group, n, lo[0], hi[0], lo[1], hi[1], lo[2], hi[2])
}
