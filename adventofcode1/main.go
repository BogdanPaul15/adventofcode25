package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Command struct {
	Direction string
	Amount    int
}

func loadCommands() ([]Command, error) {
	file, err := os.Open("input")

	if err != nil {
		return nil, err
	}

	defer file.Close()

	var results []Command

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		command := string(line[0])
		amount, err := strconv.Atoi(string(line[1:]))
		if err != nil {
			return nil, err
		}

		results = append(results, Command{command, amount})
	}

	return results, scanner.Err()
}

func main() {
	commands, err := loadCommands()

	if err != nil {

	}

	dial := 50
	maxAmount := 100
	counter := 0

	for _, command := range commands {
		switch command.Direction {
		case "R":
			counter += (dial + command.Amount) / maxAmount
			dial = (dial + command.Amount) % maxAmount
		case "L":
			distToZero := dial
			if dial == 0 {
				distToZero = maxAmount
			}

			if command.Amount >= distToZero {
				remaining := command.Amount - distToZero
				counter += 1 + (remaining / maxAmount)
			}

			dial = (dial - command.Amount) % maxAmount
			if dial < 0 {
				dial += maxAmount
			}
		}
		fmt.Println(dial)
	}
	fmt.Printf("You have %d commands\n", counter)
}
