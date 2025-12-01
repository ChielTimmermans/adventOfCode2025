package main

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestRotate(t *testing.T) {
	actual := rotate(99, "R", 1)
	assert.Equal(t, 0, actual)
	actual = rotate(0, "L", 1)
	assert.Equal(t, 99, actual)
	actual = rotate(0, "L", 25)
	assert.Equal(t, 75, actual)
}

func TestRotateWithZeros(t *testing.T) {
	type test struct {
		name           string
		start          int
		direction      string
		ticks          int
		expectedValue  int
		expectedClicks int
	}

	tests := []test{
		{
			name:           "test #1",
			start:          99,
			direction:      "R",
			ticks:          1,
			expectedValue:  0,
			expectedClicks: 1,
		},
		{
			name:           "test #2",
			start:          0,
			direction:      "L",
			ticks:          1,
			expectedValue:  99,
			expectedClicks: 0,
		},
		{
			name:           "test #3",
			start:          0,
			direction:      "L",
			ticks:          25,
			expectedValue:  75,
			expectedClicks: 0,
		},
		{
			name:           "test #4",
			start:          25,
			direction:      "L",
			ticks:          50,
			expectedValue:  75,
			expectedClicks: 1,
		},
		{
			name:           "test #5",
			start:          50,
			direction:      "R",
			ticks:          1000,
			expectedValue:  50,
			expectedClicks: 10,
		},
		{
			name:           "One rotation from 0",
			start:          0,
			direction:      "R",
			ticks:          146,
			expectedValue:  46,
			expectedClicks: 1,
		},
		{
			name:           "Lot of rotation",
			start:          0,
			direction:      "R",
			ticks:          846,
			expectedValue:  46,
			expectedClicks: 8,
		},
		{
			name:           "Lot of rotation",
			start:          2,
			direction:      "L",
			ticks:          205,
			expectedValue:  97,
			expectedClicks: 3,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual, actualZeros := rotateWithZeros(test.start, test.direction, test.ticks)
			assert.Equal(t, test.expectedValue, actual)
			assert.Equal(t, test.expectedClicks, actualZeros, "%d cmd: %s %d", test.start, test.direction, test.ticks)
		})
	}

}

func BenchmarkPart2(b *testing.B) {
	inputs := seperate(input)
	commands, err := parseCommands(inputs)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_ = part2(commands)
	}
}

func BenchmarkPart2Optimized(b *testing.B) {
	inputs := seperate(input)
	commands, err := parseCommands(inputs)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_ = part2optimized(commands)
	}
}
