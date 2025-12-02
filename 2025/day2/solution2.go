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
	var input = strings.TrimSuffix(inputDay, "\n")
	var ranges = strings.Split(input, ",")
	var range_start int
	var range_stop int
	var string_int string
	var length int
	var total = 0
	var pattern string
	var is_invalid bool

	for _, r := range ranges{
		fmt.Sscanf(r, "%d-%d", &range_start, &range_stop)
		for i:=range_start; i<=range_stop; i++{
			string_int = fmt.Sprint(i)
			length = len(string_int)
			for piece_length := 1; piece_length<= length/2; piece_length++{ 

				if length%piece_length == 0{
					pattern = string_int[:piece_length]
					is_invalid = true
					for iter:=piece_length; iter<=length-piece_length; iter=iter+piece_length{

						if pattern != string_int[iter:iter+piece_length] {
							is_invalid = false
							break
						}

					}
					if is_invalid{
						break
					}
				}
			}
			if is_invalid{
				total = total + i
			}

		}
	}

	return total
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}