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
	return len(input)
}

func part2(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	return len(input)
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}