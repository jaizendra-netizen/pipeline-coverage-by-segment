// Package coverage works out pipeline coverage (open pipeline divided by the quota still to hit) per segment.
package coverage

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Segment is one row of the report.
type Segment struct {
	Name     string
	Pipeline float64
	Quota    float64
	Coverage float64 // pipeline / quota, 0 when no quota is left
	Gap      float64 // pipeline still needed to reach the target multiple, 0 if covered
	Status   string  // covered, thin or short
}

// FromCSV reads the columns segment, open_pipeline, quota_remaining. Rows of one segment are added together.
// target is the coverage multiple you want (3 means three times the quota).
func FromCSV(r io.Reader, target float64) ([]Segment, error) {
	if target <= 0 {
		return nil, fmt.Errorf("target must be above 0")
	}
	rec, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rec) == 0 {
		return nil, fmt.Errorf("empty input")
	}
	col := map[string]int{}
	for i, h := range rec[0] {
		col[strings.TrimSpace(h)] = i
	}
	for _, need := range []string{"segment", "open_pipeline", "quota_remaining"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("missing column: %s", need)
		}
	}
	by := map[string]*Segment{}
	for _, row := range rec[1:] {
		name := strings.TrimSpace(row[col["segment"]])
		p, e1 := strconv.ParseFloat(strings.TrimSpace(row[col["open_pipeline"]]), 64)
		q, e2 := strconv.ParseFloat(strings.TrimSpace(row[col["quota_remaining"]]), 64)
		if e1 != nil || e2 != nil || p < 0 || q < 0 {
			return nil, fmt.Errorf("bad number for segment %q", name)
		}
		s := by[name]
		if s == nil {
			s = &Segment{Name: name}
			by[name] = s
		}
		s.Pipeline += p
		s.Quota += q
	}
	out := make([]Segment, 0, len(by))
	for _, s := range by {
		Fill(s, target)
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool {
		if (out[i].Quota == 0) != (out[j].Quota == 0) {
			return out[j].Quota == 0
		}
		if out[i].Coverage != out[j].Coverage {
			return out[i].Coverage < out[j].Coverage
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// Fill sets Coverage, Gap and Status for a segment.
func Fill(s *Segment, target float64) {
	if s.Quota > 0 {
		s.Coverage = s.Pipeline / s.Quota
	}
	need := s.Quota * target
	if s.Pipeline < need {
		s.Gap = need - s.Pipeline
	}
	switch {
	case s.Quota == 0:
		s.Status = "no quota left"
	case s.Coverage >= target:
		s.Status = "covered"
	case s.Coverage >= target*0.75:
		s.Status = "thin"
	default:
		s.Status = "short"
	}
}

// Render prints the table, worst coverage first, with a total row.
func Render(segs []Segment, target float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-16s %12s %12s %9s %12s  %s\n", "segment", "pipeline", "quota left", "coverage", "gap to "+strconv.FormatFloat(target, 'f', -1, 64)+"x", "status")
	t := Segment{Name: "ALL"}
	for _, s := range segs {
		fmt.Fprintf(&b, "%-16s %12.0f %12.0f %8.2fx %12.0f  %s\n", s.Name, s.Pipeline, s.Quota, s.Coverage, s.Gap, s.Status)
		t.Pipeline += s.Pipeline
		t.Quota += s.Quota
	}
	Fill(&t, target)
	fmt.Fprintf(&b, "%-16s %12.0f %12.0f %8.2fx %12.0f  %s\n", t.Name, t.Pipeline, t.Quota, t.Coverage, t.Gap, t.Status)
	return b.String()
}
