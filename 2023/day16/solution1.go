package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed example.txt
var inputDay string

func count_energized_tiles(state_matrix []string) int{
	
	return 0
}

func main(){
	var input = strings.TrimSuffix(inputDay, "\n")
	var state_matrix = strings.Split(input, "\n")
	var sol = count_energized_tiles(state_matrix)
	fmt.Println(sol)
}