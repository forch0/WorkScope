// Package analytics provides shared query plumbing for the analytical
// endpoints: reporting-period parsing, granularity bucketing, pagination,
// period comparison, and the metric-definitions catalogue (§6, §11.13).
// Shared by the api service handlers and the AI tool layer (backend/ai).
package analytics

import (
	"errors"
	"net/http"
	"strconv"
	"time"
)

// Range is the reporting period, defaulting to the last 90 days UTC.
type Range struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// Granularity buckets trend queries via date_trunc.
type Granularity string

const (
	Day   Granularity = "day"
	Week  Granularity = "week"
	Month Granularity = "month"
)

// TruncExpr maps to Postgres date_trunc unit.
func (g Granularity) TruncExpr() string { return string(g) }

// Valid reports whether g is a known granularity.
func (g Granularity) Valid() bool {
	return g == Day || g == Week || g == Month
}

// Params are the common analytical query parameters.
type Params struct {
	Range       Range       `json:"range"`
	Granularity Granularity `json:"granularity"`
	Page        int         `json:"page"`
	PageSize    int         `json:"page_size"`
	Compare     bool        `json:"compare"`
}

var ErrBadParams = errors.New("invalid query parameters")

// ParseParams extracts ?from=&to=&granularity=&page=&page_size=&compare=.
// Dates accept RFC3339 or YYYY-MM-DD; `to` is inclusive of its whole day.
func ParseParams(r *http.Request) (Params, error) {
	q := r.URL.Query()
	p := Params{Page: 1, PageSize: 50, Granularity: Day}

	now := time.Now().UTC()
	to := now
	from := now.AddDate(0, 0, -90)
	var err error
	if s := q.Get("to"); s != "" {
		if to, err = parseDay(s); err != nil {
			return p, ErrBadParams
		}
	}
	if s := q.Get("from"); s != "" {
		if from, err = parseDay(s); err != nil {
			return p, ErrBadParams
		}
	}
	// `to` inclusive: callers compare against to + 1 day or use <= to.
	if from.After(to) {
		return p, ErrBadParams
	}
	p.Range = Range{From: from, To: to}

	if g := q.Get("granularity"); g != "" {
		gr := Granularity(g)
		if !gr.Valid() {
			return p, ErrBadParams
		}
		p.Granularity = gr
	}
	if s := q.Get("page"); s != "" {
		if p.Page, err = strconv.Atoi(s); err != nil || p.Page < 1 {
			return p, ErrBadParams
		}
	}
	if s := q.Get("page_size"); s != "" {
		if p.PageSize, err = strconv.Atoi(s); err != nil || p.PageSize < 1 || p.PageSize > 200 {
			return p, ErrBadParams
		}
	}
	p.Compare = q.Get("compare") == "true"
	return p, nil
}

// ToExclusive is the upper bound for half-open [from, to] comparisons.
func (p Params) ToExclusive() time.Time { return p.Range.To.Add(24 * time.Hour) }

// PreviousRange returns the equal-length window immediately before Range
// (§6 compare_periods semantics).
func (p Params) PreviousRange() Range {
	span := p.ToExclusive().Sub(p.Range.From)
	return Range{From: p.Range.From.Add(-span), To: p.Range.To.Add(-span)}
}

func (p Params) Offset() int { return (p.Page - 1) * p.PageSize }

func parseDay(s string) (time.Time, error) {
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.UTC(), nil
	}
	return time.Parse(time.RFC3339, s)
}
