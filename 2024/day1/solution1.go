package main

import (
	"slices"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"math"
)

//go:embed day1_24.txt
var inputDay string

func main(){
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var s1 []int
	var s2 []int
	var n int 
	for _, line := range lines {
		var numbers = strings.Split(line, "   ")

		n, _ = strconv.Atoi(numbers[0])
		s1 = append(s1, n)

		n, _ = strconv.Atoi(numbers[1])
		s2 = append(s2, n)
}

	slices.Sort(s1)
	  
	slices.Sort(s2)
	
	var sum int
	for i := range s1{
		sum = sum + int(math.Abs(float64(s1[i] - s2[i])))
	}
	
	fmt.Println(sum)
}