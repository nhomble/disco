package main

import (
	"slices"
	"strings"
	"testing"
)

func TestReadFrames(t *testing.T) {
	var got [][]float64
	for frame := range readFrames(strings.NewReader("0 0.5 1\n\n  -3\t7 \n")) {
		if frame.err != nil {
			t.Fatal(frame.err)
		}
		got = append(got, frame.levels)
	}
	want := [][]float64{{0, 0.5, 1}, {}, {0, 1}}
	if !slices.EqualFunc(got, want, slices.Equal[[]float64]) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestReadFramesNamesTheBadLine(t *testing.T) {
	for _, input := range []string{"0.1\n0.2 loud\n", "0.1\nNaN\n", "0.1\n" + strings.Repeat("0.5 ", maxLine)} {
		var err error
		for frame := range readFrames(strings.NewReader(input)) {
			err = frame.err
		}
		if err == nil || !strings.HasPrefix(err.Error(), "line 2: ") {
			t.Errorf("%.20q: got error %v, want one about line 2", input, err)
		}
	}
}
