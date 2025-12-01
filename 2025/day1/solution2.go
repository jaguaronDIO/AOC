package main

import (
	_ "embed"
	"fmt"
	"math"
	"strings"
)

//go:embed input.txt
var inputDay string

func count_zeros(dial_value int, lines []string) int{
	var zero_number = 0
	var rl byte
	var shifting int
	if dial_value == 0{
		zero_number++
	}

	for _, line := range lines{
		fmt.Sscanf(line, "%c%d", &rl, &shifting)

		if rl == 'L'{
			dial_value = dial_value - shifting
		}else{
			dial_value = dial_value + shifting
		}

		if dial_value < 0{
			dial_value = 100*(int(math.Abs(float64(dial_value/100)))) + dial_value
		}else{
			dial_value = dial_value%100
		}

		if dial_value == 0{
			zero_number++
		}
	}

	return zero_number

}


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var dial_value = 50
	return count_zeros(dial_value, lines)
}

func part2(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var dial_value = 50
	var zero_number = 0
	var rl byte
	var shifting int
	var bowser int
	if dial_value == 0{
		zero_number++
	}

	for _, line := range lines{
		fmt.Sscanf(line, "%c%d", &rl, &shifting)

		if rl == 'L'{
			dial_value = dial_value - shifting
		}else{
			dial_value = dial_value + shifting
		}

		if dial_value < 0{
			bowser = int(math.Abs(float64(dial_value)))
			bowser = 1 + bowser/100
			dial_value = 100*bowser + dial_value
			zero_number = zero_number + bowser
		}else if dial_value >= 100{
			bowser = dial_value/100
			dial_value = dial_value - 100*bowser
			zero_number = zero_number + bowser
		}

	}

	return zero_number
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}