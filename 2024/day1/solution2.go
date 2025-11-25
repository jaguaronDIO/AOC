package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed day1_24.txt
var inputDay string

func main(){
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	map1 := make(map[int]int)
	map2 := make(map[int]int)
	var n int 
	var sum = 0
	for _, line := range lines {
		var numbers = strings.Split(line, "   ")

		n, _ = strconv.Atoi(numbers[0])
		map1[n] = map1[n] + 1

		n, _ = strconv.Atoi(numbers[1])
		map2[n] = map2[n] + 1
	}
	
	for k1, v1 := range map1{
		sum = sum + v1 * k1 * map2[k1]
	}
	
	fmt.Println(sum)
}