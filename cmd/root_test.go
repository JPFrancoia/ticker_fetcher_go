package cmd

import "testing"

func TestColoredPercentage(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{-1.25, "${color5}-1.25 %${color2}"},
		{0, "${color2}0.00 %${color2}"},
		{1.25, "${color4}1.25 %${color2}"},
	}

	for _, test := range tests {
		if got := coloredPercentage(test.value); got != test.want {
			t.Errorf("coloredPercentage(%v) = %q, want %q", test.value, got, test.want)
		}
	}
}
