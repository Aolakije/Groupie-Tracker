package service

import "testing"

func TestNormalizeDate(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"14-12-1973", "1973-12-14"},
		{"*26-03-2001", "2001-03-26"},
		{" 01-01-2020 ", "2020-01-01"},
	}
	for _, tt := range tests {
		got, err := NormalizeDate(tt.in)
		if err != nil {
			t.Fatalf("NormalizeDate(%q) error: %v", tt.in, err)
		}
		if got != tt.want {
			t.Fatalf("NormalizeDate(%q) = %q; want %q", tt.in, got, tt.want)
		}
	}
}

func TestCountryAndLocationLabels(t *testing.T) {
	if got := CountryLabel("usa"); got != "USA" {
		t.Fatalf("CountryLabel(usa)=%q; want USA", got)
	}
	if got := CountryLabel("new_zealand"); got != "New Zealand" {
		t.Fatalf("CountryLabel(new_zealand)=%q; want New Zealand", got)
	}
	if got := CountryLabel("brasil"); got != "Brazil" {
		t.Fatalf("CountryLabel(brasil)=%q; want Brazil", got)
	}
	if got := LocationLabel("los_angeles-usa"); got != "Los Angeles, USA" {
		t.Fatalf("LocationLabel(los_angeles-usa)=%q; want Los Angeles, USA", got)
	}
}
