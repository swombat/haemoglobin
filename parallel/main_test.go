package main

import (
	"slices"
	"testing"
)

func TestNoBloodLoss(t *testing.T) {
	for _, args := range [][]string{nil, {"build", "hello world.blood", "--", "", "O+", "O+"}} {
		want := slices.Clone(args)
		if got := circulate(args); !slices.Equal(got, want) {
			t.Fatalf("transfused %q, received %q", want, got)
		}
	}
}