package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type knob struct {
	knobPosition int
	zeroCount    int
}

func main() {
	var knob knob
	combos := lineParser()
	zeroCount := knobTurner(&knob, combos)
	fmt.Printf("zeroCount: %d\n", zeroCount)
}

func (k *knob) turnLeft(i int) {
	k.knobPosition -= i
}

func (k *knob) turnRight(i int) {
	k.knobPosition += i
}

func lineParser() []string {
	var comboList []string

	combo, err := os.ReadFile("input")
	if err != nil {
		log.Print(err)
	}
	comboStr := string(combo)

	comboList = append(comboList, strings.Split(strings.TrimSpace(comboStr), "\n")...)

	return comboList
}

func trueMod(a, b int) int {
	return (a%b + b) % b
}

func knobTurner(k *knob, list []string) int {
	k.knobPosition = 50
	fmt.Printf("initial knobP: %d\n", k.knobPosition)

	for _, line := range list {
		clicks, err := strconv.Atoi(line[1:])
		if err != nil {
			log.Print(err)
		}
		direction := line[:1]

		// fmt.Printf("dir: %s, clicks: %d\n", direction, clicks)

		if direction == "L" {
			fmt.Printf("L: %d\n", clicks)
			k.turnLeft(clicks)
		}

		if direction == "R" {
			fmt.Printf("R: %d\n", clicks)
			k.turnRight(clicks)
		}

		k.knobPosition = trueMod(k.knobPosition, 100)
		// newPosition := k.knobPosition
		// fmt.Printf("new: %d\n", newPosition)
		// fmt.Printf("modulo test: %d\n", trueMod(-18, 100))

		fmt.Printf("knob: %d\n", k.knobPosition)

		if k.knobPosition == 0 {
			k.zeroCount++
			fmt.Printf("zero: %d\n", k.zeroCount)
		}
	}
	return k.zeroCount
}
