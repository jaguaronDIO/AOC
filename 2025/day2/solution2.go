package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var inputDay string


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var ranges = strings.Split(input, ",")
	var range_start int
	var range_stop int
	for _, r := range ranges{
		fmt.Sscanf(r, "%d-%d", &range_start, &range_stop)
		
	}

	return 0
}

func part2(inputDay string) int{
	return 0
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}