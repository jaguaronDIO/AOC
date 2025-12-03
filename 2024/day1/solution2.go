package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"slices"
	"math"
)

//go:embed input.txt
var inputDay string

func part1(inputDay string) int{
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
	return sum
}

func part2(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var n int 
	var sum = 0
	var s1 []int
	var s2 []int
	n = 0 

	for _, line := range lines {
		var numbers = strings.Split(line, "   ")

		n, _ = strconv.Atoi(numbers[0])
		s1 = append(s1, n)

		n, _ = strconv.Atoi(numbers[1])
		s2 = append(s2, n)
}

	slices.Sort(s1)
	  
	slices.Sort(s2)
	
	sum = 0
	for i := range s1{
		sum = sum + int(math.Abs(float64(s1[i] - s2[i])))
	}
	return sum
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}