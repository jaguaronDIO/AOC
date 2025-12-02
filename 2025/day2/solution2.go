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
	var string_int string
	var length int
	var total = 0
	for _, r := range ranges{
		fmt.Sscanf(r, "%d-%d", &range_start, &range_stop)
		for i:=range_start; i<=range_stop; i++{
			string_int = fmt.Sprint(i)
			length = len(string_int)
			if length%2 == 0{
				if string_int[:length/2] == string_int[length/2:]{
					total = total+i
				}
			}

		}
	}

	return total
}

func part2(inputDay string) int{
	return 0
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}