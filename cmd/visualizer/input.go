package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

const maxLine = 1 << 20

type frame struct {
	levels []float64
	err    error
}

// readFrames closes the channel at the end of the input.
func readFrames(r io.Reader) <-chan frame {
	frames := make(chan frame)
	go func() {
		defer close(frames)
		lines := bufio.NewScanner(r)
		lines.Buffer(nil, maxLine)
		number := 1
		for ; lines.Scan(); number++ {
			levels, err := parseLevels(lines.Text())
			if err != nil {
				err = fmt.Errorf("line %d: %w", number, err)
			}
			frames <- frame{levels, err}
		}
		if err := lines.Err(); err != nil {
			frames <- frame{err: fmt.Errorf("line %d: %w", number, err)}
		}
	}()
	return frames
}

func parseLevels(line string) ([]float64, error) {
	fields := strings.Fields(line)
	levels := make([]float64, len(fields))
	for i, field := range fields {
		level, err := strconv.ParseFloat(field, 64)
		if err != nil || math.IsNaN(level) {
			return nil, fmt.Errorf("%q is not a number", field)
		}
		levels[i] = min(1, max(0, level))
	}
	return levels, nil
}
