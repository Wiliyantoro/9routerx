// 9RouterX — source port and modifications by https://github.com/yanstd888/
package tune

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/pricing"
)

// Call is one recorded request, read back as the replay needs it: when it
// happened, which stream (API client) it belongs to, and how many prompt and
// output tokens it carried.
type Call struct {
	Time   time.Time
	Stream string
	Model  string // "provider/model", the unit advice is given per
	Prompt int
	Out    int
}

// FromRows reads usageHistory rows into calls. Rows without a parsable
// timestamp are dropped: they cannot be placed in a stream's order. The
// stream is the API client that made the calls, falling back to the provider
// credential and then the connection for rows written before the client was
// recorded.
func FromRows(rows []db.UsageHistoryRow) []Call {
	out := make([]Call, 0, len(rows))
	for _, r := range rows {
		t, err := time.Parse(time.RFC3339, r.Timestamp)
		if err != nil {
			continue
		}
		stream := r.ClientKey
		if stream == "" {
			stream = r.APIKey
		}
		if stream == "" {
			stream = r.ConnectionID
		}
		out = append(out, Call{
			Time:   t,
			Stream: stream,
			Model:  strings.ToLower(r.Provider) + "/" + strings.ToLower(r.Model),
			Prompt: r.PromptTokens,
			Out:    r.CompletionTokens,
		})
	}
	return out
}

// Weights is what a provider charges for each kind of token against one of
// plain input, taken from the router's own price table.
type Weights struct {
	Read, Write, Out float64
}

func weightsFor(model string) Weights {
	provider, name, _ := strings.Cut(model, "/")
	p, ok := pricing.GetPricingForModel(provider, name)
	if !ok {
		return Weights{}
	}
	w := Weights{Read: p.CachedPer1M, Write: p.CacheCreationPer1M, Out: p.OutputPer1M}
	if w.Read == 0 {
		w.Read = p.InputPer1M
	}
	if w.Write == 0 {
		w.Write = p.InputPer1M
	}
	return w
}

// Point is one window tried and what the period would have cost with it,
// and how many compactions it would have made there.
type Point struct {
	Value    int     `json:"value"`
	Cost     float64 `json:"cost"`
	Compacts int     `json:"compacts"`
}

// Facts are what a replay found of the user's habits, said beside the advice
// so it reads as theirs.
type Facts struct {
	Calls    int     `json:"calls"`
	Streams  int     `json:"streams"`
	Compacts int     `json:"compacts,omitempty"` // seen in the period
	Peak     int     `json:"peak,omitempty"`     // the median prompt a compaction was made at
	After    int     `json:"after,omitempty"`    // the median prompt right after one
	Growth   int     `json:"growth,omitempty"`   // the median a prompt grows by from one call to the next
	Rework   int     `json:"rework,omitempty"`   // what a compaction costs to read back, in the calls after it
	Long     float64 `json:"long,omitempty"`     // of the calls, the share that reached past the window advised
	Sessions int     `json:"sessions,omitempty"` // streams that reached a compaction
}

// Compaction is the window advised for one model of an agent.
type Compaction struct {
	Model   string  `json:"model"`
	Current int     `json:"current"` // the window it runs with
	Window  int     `json:"window"`  // the model's, which caps a setting
	Best    int     `json:"best"`
	Cost    float64 `json:"cost"` // with Current, the period's weighted tokens
	Low     float64 `json:"low"`  // with Best
	Curve   []Point `json:"curve"`
	Facts   Facts   `json:"facts"`
}

// CompactOpts says how an agent compacts: the windows it takes, and how far
// below the window it sets it really compacts. The zero value of Window means
// the model's whole window is unknown, and then nothing short of Max caps a
// setting.
type CompactOpts struct {
	Min, Max int
	Step     int
	// Reserve is what the agent keeps free under the window.
	Reserve int
	// Current is the window it runs with now; 0 when nothing sets one, and
	// tune takes it from where its compactions were made.
	Current int
	// Default is the window the agent defaults to under auto-compaction
	// when Current is 0 and fewer than 3 compactions have been observed.
	Default int
	// Window is the model's whole window, the most a setting can give.
	Window int
}

// DefaultOpts is the advisor's own bounds, the ones magpie's caller uses for
// a model whose window it does not know: 50K to 1M, in 10K steps, keeping
// 33K free under the setting.
func DefaultOpts() CompactOpts {
	return CompactOpts{Min: 50000, Max: 1000000, Step: 10000, Reserve: 33000}
}

const (
	// a drop to under this share of the prompt before is a compaction
	dropShare = 0.6
	// and only from a prompt at least this long
	dropFrom = 20000
	// the calls after a compaction its rework is counted over
	reworkCalls = 10
	// windows within this share of the cheapest cost the same: the least
	// that is worth changing a setting for
	sameCost = 0.03
)

// streams groups calls by the stream they are in, each oldest first.
func streams(cs []Call) [][]Call {
	by := map[string][]Call{}
	for _, c := range cs {
		by[c.Stream] = append(by[c.Stream], c)
	}
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([][]Call, 0, len(keys))
	for _, k := range keys {
		s := by[k]
		slices.SortStableFunc(s, func(a, b Call) int { return a.Time.Compare(b.Time) })
		out = append(out, s)
	}
	return out
}

func compacted(prev, cur int) bool {
	return prev >= dropFrom && float64(cur) < dropShare*float64(prev)
}

func median(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	return s[len(s)/2]
}

// observe reads, from an agent's own calls, how its conversations grow and
// what its compactions came to.
func observe(ss [][]Call) Facts {
	var f Facts
	var peaks, afters, growths, reworks []int
	for _, s := range ss {
		f.Streams++
		f.Calls += len(s)
		var ds []int
		cuts := []int{}
		for i := 1; i < len(s); i++ {
			if compacted(s[i-1].Prompt, s[i].Prompt) {
				peaks = append(peaks, s[i-1].Prompt)
				afters = append(afters, s[i].Prompt)
				cuts = append(cuts, i)
				continue
			}
			if d := s[i].Prompt - s[i-1].Prompt; d >= 0 {
				ds = append(ds, d)
			}
		}
		if len(cuts) > 0 {
			f.Sessions++
		}
		g := median(ds)
		growths = append(growths, ds...)
		// what the calls after a compaction read back beyond the stream's
		// usual growth: the files and results the summary left out
		for _, at := range cuts {
			end := at + reworkCalls
			if end >= len(s) {
				continue
			}
			extra := s[end].Prompt - s[at].Prompt - reworkCalls*g
			ok := true
			for j := at + 1; j <= end; j++ {
				if compacted(s[j-1].Prompt, s[j].Prompt) {
					ok = false
				}
			}
			if ok {
				reworks = append(reworks, max(0, extra))
			}
		}
	}
	f.Compacts = len(peaks)
	f.Peak, f.After, f.Growth, f.Rework = median(peaks), median(afters), median(growths), median(reworks)
	return f
}

// base is a stream's first prompt: what every call of it starts from
// (the system prompt, the tools), which a compaction keeps.
func base(ss [][]Call) int {
	var firsts []int
	for _, s := range ss {
		if len(s) > 0 {
			firsts = append(firsts, s[0].Prompt)
		}
	}
	return median(firsts)
}

// replayCompact is what the streams would have cost compacting at
// threshold: each call's prompt grows by what it grew by, a compaction is
// made when it would pass the threshold, and the agent's own compactions are
// left out, the prompt after them going on from where it was. A compaction
// reads the whole prompt, writes a summary (after less base, as output), and
// the next call writes the summary to the cache, and the calls after it read
// back rework.
func replayCompact(ss [][]Call, threshold, after, b, rework int, w Weights) (float64, int, int) {
	cost, n, over := 0.0, 0, 0
	summary := max(0, after-b)
	for _, s := range ss {
		if len(s) == 0 {
			continue
		}
		ctx := s[0].Prompt
		cost += float64(ctx)*w.Write + float64(s[0].Out)*w.Out
		for i := 1; i < len(s); i++ {
			d := s[i].Prompt - s[i-1].Prompt
			if d < 0 || compacted(s[i-1].Prompt, s[i].Prompt) {
				d = 0
			}
			if ctx+d > threshold && ctx > after {
				cost += float64(ctx)*w.Read + float64(summary)*w.Out + float64(summary+rework)*w.Write
				ctx = after + rework
				n++
			}
			if ctx+d > threshold {
				over++
			}
			cost += float64(ctx)*w.Read + float64(d)*w.Write + float64(s[i].Out)*w.Out
			ctx += d
		}
	}
	return cost, n, over
}

// Compact advises the window to compact at for one model's calls of an
// agent, or nil when there is too little to go on: a few calls, or no price
// known for the model.
func Compact(cs []Call, o CompactOpts) *Compaction {
	ss := streams(cs)
	f := observe(ss)
	if f.Calls < 50 || f.Streams == 0 || len(cs) == 0 {
		return nil
	}
	model := cs[0].Model
	w := weightsFor(model)
	if w.Read == 0 && w.Write == 0 && w.Out == 0 {
		return nil
	}
	b := base(ss)
	after := f.After
	if after == 0 {
		// no compaction seen: the summary an agent writes is some 10K over
		// what the conversation started from
		after = b + 10000
	}
	rework := f.Rework
	if f.Compacts < 5 {
		rework = max(rework, 10000)
	}
	cur := o.Current
	if cur == 0 {
		switch {
		case f.Compacts >= 3:
			cur = roundTo(f.Peak+o.Reserve, o.Step)
		case o.Default > 0:
			cur = o.Default
		case o.Window > 0:
			cur = o.Window
		default:
			cur = o.Max
		}
	}
	// the agent compacts at the smaller of the setting and the model's
	// window: a 500K setting on a 200K model runs at 200K.
	top := o.Max
	if o.Window > 0 {
		cur = min(cur, o.Window)
		top = min(o.Max, o.Window)
	}
	// a window that leaves little room over the summary compacts over and
	// over: it keeps at least half the summary's size, or twenty calls'
	// growth, free over it
	floor := max(o.Min, roundUp(after+max(after/2, 20*f.Growth)+o.Reserve, o.Step))
	r := &Compaction{Model: model, Current: cur, Window: o.Window, Facts: f}
	run := func(v int) Point {
		c, n, _ := replayCompact(ss, max(after+1, v-o.Reserve), after, b, rework, w)
		return Point{Value: v, Cost: c, Compacts: n}
	}
	now := run(cur)
	r.Cost = now.Cost
	for v := floor; v <= top; v += o.Step {
		r.Curve = append(r.Curve, run(v))
	}
	if len(r.Curve) == 0 {
		return nil
	}
	low := slices.MinFunc(r.Curve, func(a, b Point) int { return cmpF(a.Cost, b.Cost) })
	// of the windows within 1% of the cheapest, the largest: fewer
	// compactions lose less of what the conversation knew
	best := low
	for _, p := range r.Curve {
		if p.Cost <= low.Cost*1.01 && p.Value > best.Value {
			best = p
		}
	}
	r.Best, r.Low = best.Value, best.Cost
	// it only says to change what would save 3% or more
	if r.Cost <= 0 || (r.Cost-r.Low)/r.Cost < sameCost {
		r.Best, r.Low = cur, r.Cost
	}
	_, _, over := replayCompact(ss, max(after+1, r.Best-o.Reserve), after, b, rework, w)
	f.Long = float64(over) / float64(max(1, f.Calls))
	r.Facts = f
	return r
}

// Advise runs the advisor per model over rows, in model order, and returns
// only the models there was enough data for. Read-only: it changes nothing.
func Advise(rows []db.UsageHistoryRow, o CompactOpts) []Compaction {
	by := map[string][]Call{}
	for _, c := range FromRows(rows) {
		by[c.Model] = append(by[c.Model], c)
	}
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []Compaction
	for _, k := range keys {
		if r := Compact(by[k], o); r != nil {
			out = append(out, *r)
		}
	}
	return out
}

func roundTo(v, step int) int {
	if step <= 0 {
		return v
	}
	return (v + step/2) / step * step
}

func roundUp(v, step int) int {
	if step <= 0 {
		return v
	}
	return (v + step - 1) / step * step
}

func cmpF(a, b float64) int {
	return cmp.Compare(a, b)
}
