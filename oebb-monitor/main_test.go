package main

import (
	"testing"
)

func TestMinutesFromNow(t *testing.T) {
	tests := []struct {
		name            string
		absoluteMinutes int
		nowMinutes      int
		expected        int
	}{
		{"Same time", 720, 720, 0},
		{"10 mins future", 730, 720, 10},
		{"10 mins past", 710, 720, -10},
		{"Midnight wrap future (now 23:55, dep 00:05)", 5, 1435, 10},
		{"Midnight wrap past (now 00:05, dep 23:55)", 1435, 5, -10},
		{"Far future (now 12:00, dep 01:21 tomorrow)", 81, 720, 801},
		{"Far future boundary (now 20:00, dep 08:00 tomorrow)", 480, 1200, 720},
		{"Far future just over boundary (now 20:00, dep 08:01 tomorrow)", 481, 1200, 721},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := minutesFromNow(tt.absoluteMinutes, tt.nowMinutes)
			if got != tt.expected {
				t.Errorf("minutesFromNow(%d, %d) = %d; want %d", tt.absoluteMinutes, tt.nowMinutes, got, tt.expected)
			}
		})
	}
}
