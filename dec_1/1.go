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
	var distance int
	if k.knobPosition == 0 {
		distance = 100
	} else {
		distance = k.knobPosition
	}
	if i >= distance {
		k.zeroCount += (i-distance)/100 + 1
	}
	k.knobPosition -= i
}

func (k *knob) turnRight(i int) {
	var distance int
	if k.knobPosition == 0 {
		distance = 100
	} else {
		distance = 100 - k.knobPosition
	}
	if i >= distance {
		k.zeroCount += (i-distance)/100 + 1
	}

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
		fmt.Printf("preTurnKnob: %d\n", k.knobPosition)
		clicks, err := strconv.Atoi(line[1:])
		if err != nil {
			log.Print(err)
		}
		direction := line[:1]

		if direction == "L" {
			fmt.Printf("L: %d\n", clicks)
			k.turnLeft(clicks)
		}

		if direction == "R" {
			fmt.Printf("R: %d\n", clicks)
			k.turnRight(clicks)
		}

		k.knobPosition = trueMod(k.knobPosition, 100)

		fmt.Printf("postKnob: %d\n", k.knobPosition)

		fmt.Printf("zero: %d\n", k.zeroCount)
		fmt.Println("")
	}
	return k.zeroCount
}
