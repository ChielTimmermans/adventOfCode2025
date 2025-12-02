package main

import (
	_ "embed"
	"fmt"
	"log"
	"strconv"
	"strings"
)

//go:embed input.txt
var input []byte

type ProductRange struct {
	Start int
	End   int
}

func main() {
	inputs := seperate(input)
	commands, err := parseCommands(inputs)
	if err != nil {
		log.Fatalf("parse commands: %v", err)
	}

	value := part1(commands)
	fmt.Printf("value: %v\n", value)
	value = part2(commands)
	fmt.Printf("value part 2: %v\n", value)
}

func seperate(input []byte) []string {
	return strings.Split(string(input), ",")
}

func parseCommands(inputs []string) ([]ProductRange, error) {
	commands := make([]ProductRange, 0, len(inputs))

	for _, input := range inputs {
		if input == "" {
			continue
		}

		inputs := strings.Split(input, "-")

		if len(inputs) != 2 {
			return nil, fmt.Errorf("invalid range: %v", inputs)
		}

		start, err := strconv.Atoi(inputs[0])
		if err != nil {
			return nil, err
		}

		end, err := strconv.Atoi(inputs[1])
		if err != nil {
			return nil, err
		}

		commands = append(commands, ProductRange{Start: start, End: end})
	}

	return commands, nil
}

func part1(commands []ProductRange) int {
	output := 0

	for _, x := range commands {
		for _, y := range detectedDoubleSequences(x.Start, x.End) {
			output += y
		}
	}

	return output
}

func detectedDoubleSequences(start, end int) []int {
	result := make([]int, 0)
	for i := start; i <= end; i++ {
		if containsDoubleSequence(i) {
			result = append(result, i)
		}
	}

	return result
}

func containsDoubleSequence(number int) bool {
	value := strconv.Itoa(number)

	for i := 1; i < len(value); i++ {
		var previous string
		isValid := true

		if len(value)%i != 0 {
			continue
		}

		if len(value)/i != 2 {
			continue
		}

		for j := 0; j < len(value); j += i {
			if previous == "" {
				previous = value[j : j+i]
				continue
			}

			if previous != value[j:j+i] {
				isValid = false
			}

			previous = value[j : j+i]
		}

		if isValid {
			return true
		}
	}

	return false
}

func part2(commands []ProductRange) int {
	output := 0

	for _, x := range commands {
		for _, y := range detectedSequences(x.Start, x.End) {
			output += y
		}
	}

	return output
}

func detectedSequences(start, end int) []int {
	result := make([]int, 0)
	for i := start; i <= end; i++ {
		if containsSequence(i) {
			result = append(result, i)
		}
	}

	return result
}

func containsSequence(number int) bool {
	value := strconv.Itoa(number)

	for i := 1; i < len(value); i++ {
		var previous string
		isValid := true

		if len(value)%i != 0 {
			continue
		}

		for j := 0; j < len(value); j += i {
			if previous == "" {
				previous = value[j : j+i]
				continue
			}

			if previous != value[j:j+i] {
				isValid = false
			}

			previous = value[j : j+i]
		}

		if isValid {
			return true
		}
	}

	return false
}
