package main

import (
	"testing"
)

func TestConvert(t *testing.T) {
	got := Convert(26)
	want := 79.0

	if got != want {
		t.Errorf("Error: got %.1f want %.1f", got, want)
	}
}
