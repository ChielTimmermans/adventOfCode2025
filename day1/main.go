package main

import (
	_ "embed"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
)

//go:embed input.txt
var input []byte

type Command struct {
	Direction string
	Ticks     int
}

func main() {
	inputs := seperate(input)
	commands, err := parseCommands(inputs)
	if err != nil {
		log.Fatal("parse commands: %w", err)
	}

	value := part1(commands)
	fmt.Printf("value: %v\n", value)
	value = part2(commands)
	fmt.Printf("value part 2: %v\n", value)
	value = part2optimized(commands)
	fmt.Printf("value part 2 optimized: %v\n", value)
}

func seperate(input []byte) []string {
	return strings.Split(string(input), "\n")
}

func parseCommands(inputs []string) ([]Command, error) {
	commands := make([]Command, 0, len(inputs))

	for _, input := range inputs {
		if input == "" {
			continue
		}

		amount, err := strconv.Atoi(input[1:])
		if err != nil {
			return nil, err
		}

		commands = append(commands, Command{Direction: string(input[0]), Ticks: amount})
	}

	return commands, nil
}

func part1(commands []Command) int {
	position := 50
	count := 0
	for _, command := range commands {
		position = rotate(position, command.Direction, command.Ticks)

		if position == 0 {
			count++
		}
	}

	// fmt.Printf("position: %v\n", position)
	// fmt.Printf("count: %v\n", count)

	return count
}

func rotate(current int, direction string, amount int) int {
	switch direction {
	case "L":
		current = current - amount
	case "R":
		current = current + amount
	}

	return mod(current, 100)
}

func part2optimized(commands []Command) int {
	position := 50
	clicks := 0
	count := 0
	for _, command := range commands {
		position, clicks = rotateWithZeros(position, command.Direction, command.Ticks)

		count += clicks
	}

	// fmt.Printf("position: %v\n", position)
	// fmt.Printf("count: %v\n", count)

	return count
}

func rotateWithZeros(current int, direction string, ticks int) (int, int) {
	target := current
	switch direction {
	case "L":
		target = current - ticks
	case "R":
		target = current + ticks
	}

	// Count how many multiples of 100 we cross (not including starting point)
	clicks := 0

	if target > current {
		// Moving right: count multiples in range (current, target]
		clicks = int(math.Floor(float64(target)/100.0)) - int(math.Floor(float64(current)/100.0))
	} else if target < current {
		// Moving left: count multiples in range [target, current)
		clicks = int(math.Floor(float64(current-1)/100.0)) - int(math.Floor(float64(target-1)/100.0))
	}

	return mod(target, 100), clicks
}

func mod(a, b int) int {
	return (a%b + b) % b
}

func part2(commands []Command) int {
	position := 50
	rotations := 0
	for _, command := range commands {
		for range command.Ticks {
			switch command.Direction {
			case "R":
				position += 1
			case "L":
				position -= 1
			}
			position = mod(position, 100)
			if position == 0 {
				rotations++
			}
		}
	}

	// fmt.Printf("position: %v\n", position)
	// fmt.Printf("count: %v\n", rotations)

	return rotations
}
