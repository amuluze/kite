//go:build darwin && !ios

package main

import (
	"testing"
	"time"
)

func TestMetalCycleWantsOn(t *testing.T) {
	cases := []struct {
		sec  float64
		want bool
	}{
		{0, true},
		{19.99, true},
		{20.0, false},
		{29.99, false},
		{30.0, true},
		{49.99, true},
		{50.0, false},
		{59.99, false},
		{60.0, true},
	}
	for _, tc := range cases {
		d := time.Duration(tc.sec * float64(time.Second))
		if got := metalCycleWantsOn(d); got != tc.want {
			t.Errorf("metalCycleWantsOn(%vs) = %v, want %v", tc.sec, got, tc.want)
		}
	}
}
