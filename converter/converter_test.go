package converter_test

import (
	"math"
	"testing"

	"github.com/NightyBlazy/unitconv/converter"
)

func TestResolve(t *testing.T) {
	cases := []struct {
		input    string
		wantAbbr string
		wantErr  bool
	}{
		{"GB", "GB", false},
		{"gb", "GB", false},
		{"GiB", "GiB", false},
		{"gib", "GiB", false},
		{"B", "B", false},
		{"byte", "B", false},
		{"bit", "b", false},
		{"MB", "MB", false},
		{"xyz", "", true},
	}

	for _, c := range cases {
		u, err := converter.Resolve(c.input)
		if c.wantErr {
			if err == nil {
				t.Errorf("Resolve(%q): expected error, got none", c.input)
			}
			continue
		}
		if err != nil {
			t.Errorf("Resolve(%q): unexpected error: %v", c.input, err)
			continue
		}
		if u.Abbreviation != c.wantAbbr {
			t.Errorf("Resolve(%q): got abbr %q, want %q", c.input, u.Abbreviation, c.wantAbbr)
		}
	}
}

func TestConvert(t *testing.T) {
	cases := []struct {
		value    float64
		from     string
		to       string
		expected float64
		epsilon  float64
	}{
		{1, "GB", "MB", 1000, 0.001},
		{1, "GiB", "MiB", 1024, 0.001},
		{1, "TB", "GB", 1000, 0.001},
		{1024, "MiB", "GiB", 1, 1e-10},
		{8, "b", "B", 1, 1e-10},
		{1, "KB", "b8", 1000, 0.001},
	}

	for _, c := range cases {
		src, _ := converter.Resolve(c.from)
		dst, _ := converter.Resolve(c.to)
		result := converter.Convert(c.value, src, dst)
		if math.Abs(result-c.expected) > c.epsilon {
			t.Errorf("Convert(%g %s -> %s): got %g, want %g", c.value, c.from, c.to, result, c.expected)
		}
	}
}
