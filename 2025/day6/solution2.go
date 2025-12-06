package main

import (
	_ "embed"
	"fmt"
	"strings"
	"strconv"
)

//go:embed input.txt
var inputDay string


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var nb_lines = len(lines)
	var last_line = strings.Fields(lines[nb_lines-1])
	var nb_col = len(last_line)
	tab_tot := make([]int, nb_col)
	var current_int int
	var current_line []string
	var total int

	for i,line:=range lines[:nb_lines-1]{
		if i==0{
			current_line = strings.Fields(line)
			for j,e:=range current_line{
				tab_tot[j], _ = strconv.Atoi(e)
			}
		}else{
			current_line = strings.Fields(line)
			for j,e:=range current_line{
				current_int, _ = strconv.Atoi(e)
				if last_line[j] == "*"{
					tab_tot[j] = tab_tot[j]*current_int
				}else{
					tab_tot[j] = tab_tot[j]+current_int
				}
			}
		}
	}

	for _,e :=range tab_tot{
		total = total + e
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