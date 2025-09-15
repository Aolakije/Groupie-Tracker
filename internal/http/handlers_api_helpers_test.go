package server

import (
	"net/url"
	"testing"
	"time"
)

func TestParseIntOr(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		def  int
		want int
	}{
		{"", 7, 7},
		{"  42 ", 0, 42},
		{"abc", 3, 3},
		{"-10", 5, -10},
	}
	for _, tc := range cases {
		if got := parseIntOr(tc.in, tc.def); got != tc.want {
			t.Errorf("parseIntOr(%q,%d) = %d; want %d", tc.in, tc.def, got, tc.want)
		}
	}
}

func TestExtractArtistID(t *testing.T) {
	t.Parallel()
	cases := []struct {
		path string
		ok   bool
		id   int
	}{
		{"/api/v1/artists/5", true, 5},
		{"/api/v1/artists/5/relation", true, 5},
		{"/api/v1/artists/xyz", false, 0},
		{"/api/v1/artists", false, 0},
		{"/", false, 0},
	}
	for _, tc := range cases {
		id, ok := extractArtistID(tc.path)
		if ok != tc.ok || id != tc.id {
			t.Errorf("extractArtistID(%q) = (%v,%d); want (%v,%d)", tc.path, ok, id, tc.ok, tc.id)
		}
	}
}

func TestBucketLabel(t *testing.T) {
	t.Parallel()
	// Year
	if got := bucketLabel("2019", "year"); got != "2019" {
		t.Errorf("bucketLabel(year) = %q; want %q", got, "2019")
	}
	// Month
	wantMonth := "March 2019"
	if got := bucketLabel("2019-03", "month"); got != wantMonth {
		t.Errorf("bucketLabel(month) = %q; want %q", got, wantMonth)
	}
	// Day
	wantDay := "2 January 2020"
	if got := bucketLabel("2020-01-02", "day"); got != wantDay {
		t.Errorf("bucketLabel(day) = %q; want %q", got, wantDay)
	}
	// Unknown group → passthrough
	if got := bucketLabel("whatever", "quarter"); got != "whatever" {
		t.Errorf("bucketLabel(unknown) = %q; want passthrough %q", got, "whatever")
	}
}

func TestParseDateRangeFromQuery(t *testing.T) {
	t.Parallel()

	// Helper to build url.Values quickly
	build := func(m map[string]string) url.Values {
		v := url.Values{}
		for k, val := range m {
			v.Set(k, val)
		}
		return v
	}

	// 1) from/to both required
	if _, _, _, err := parseDateRangeFromQuery(build(map[string]string{"from": "2020-01-01"})); err == nil {
		t.Errorf("expected error when only 'from' is provided")
	}
	if _, _, _, err := parseDateRangeFromQuery(build(map[string]string{"to": "2020-12-31"})); err == nil {
		t.Errorf("expected error when only 'to' is provided")
	}
	// 2) invalid lengths
	if _, _, _, err := parseDateRangeFromQuery(build(map[string]string{"from": "2020-1-1", "to": "2020-12-31"})); err == nil {
		t.Errorf("expected error for malformed 'from'")
	}
	// 3) valid range
	from, to, ok, err := parseDateRangeFromQuery(build(map[string]string{"from": "2019-01-01", "to": "2019-12-31"}))
	if err != nil || !ok || from != "2019-01-01" || to != "2019-12-31" {
		t.Errorf("valid from/to parsed as (%q,%q,%v,%v)", from, to, ok, err)
	}
	// 4) year only
	from, to, ok, err = parseDateRangeFromQuery(build(map[string]string{"year": "2021"}))
	if err != nil || !ok {
		t.Fatalf("year only failed: ok=%v err=%v", ok, err)
	}
	if from != "2021-01-01" || to != "2021-12-31" {
		t.Errorf("year only produced %q..%q", from, to)
	}
	// 5) year + month (leap year)
	from, to, ok, err = parseDateRangeFromQuery(build(map[string]string{"year": "2020", "month": "02"}))
	if err != nil || !ok {
		t.Fatalf("year+month failed: ok=%v err=%v", ok, err)
	}
	if from != "2020-02-01" || to != "2020-02-29" {
		t.Errorf("expected 2020-02-01..2020-02-29, got %q..%q", from, to)
	}
	// 6) invalid year
	if _, _, _, err = parseDateRangeFromQuery(build(map[string]string{"year": "abcd"})); err == nil {
		t.Errorf("expected error for invalid year")
	}
	// 7) invalid month
	if _, _, _, err = parseDateRangeFromQuery(build(map[string]string{"year": "2020", "month": "13"})); err == nil {
		t.Errorf("expected error for invalid month >12")
	}
	// 8) no filters
	from, to, ok, err = parseDateRangeFromQuery(url.Values{})
	if err != nil || ok || from != "" || to != "" {
		t.Errorf("no filters => expected ok=false, empty from/to; got ok=%v, from=%q, to=%q, err=%v", ok, from, to, err)
	}

	// Sanity check the month boundary math using time package.
	first := time.Date(2023, 11, 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Format("2006-01-02")
	if last != "2023-11-30" {
		t.Errorf("internal sanity: expected last day of Nov 2023 is 30, got %s", last)
	}
}
