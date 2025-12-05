package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"sort"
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
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var before_space = true
	var range_start, range_stop int
	var fresh []Range
	current_range := Range{start : 0,stop:0}
	var total int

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
			break
		}

	}

	sort.Slice(fresh, func(i, j int) bool {
		return fresh[i].start < fresh[j].start
	})

	var r_copy Range

	for i, r1:=range fresh{
		r_copy = r1
		for j:=range i{
			if r_copy.start <= fresh[j].stop{
				r_copy.start = fresh[j].stop + 1
			}
		}
		if r_copy.stop >= r_copy.start{
			total = total + r_copy.stop-r_copy.start + 1
		}
	}

	
	return total

}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}