package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

type Range struct {
	start int
	stop  int
}


//go:embed input.txt
var inputDay string


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var before_space = true
	var range_start, range_stop int
	var fresh []Range
	current_range := Range{start : 0,stop:0}
	var total int
	var available int

	for _, line := range lines{
		if before_space{
			if line==""{
				before_space = false
			}else{
				fmt.Sscanf(line, "%d-%d", &range_start, &range_stop)
				current_range.start = range_start
				current_range.stop = range_stop
				fresh = append(fresh, current_range)
			}
		}else{
			available, _ = strconv.Atoi(line)
			for _, r:=range fresh{
				if available >= r.start && available<=r.stop{
					total++
					break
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