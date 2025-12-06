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
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var nb_lines = len(lines)
	var last_line = strings.Fields(lines[nb_lines-1])
	var nb_col = len(last_line)
	tab_tot := make([]int, nb_col)
	for i :=range nb_col{
		if last_line[i] == "*"{
			tab_tot[i] = 1
		}
	}
	
	tab_len := make([]int, nb_col)

	var current_line []string

	var current_len int
	var total int

	for _,line:=range lines[:nb_lines-1]{
		current_line = strings.Fields(line)
		for j:=range nb_col{
			current_len = len(current_line[j])
			if current_len>tab_len[j]{
				tab_len[j] = current_len
			}
		}
	}

	var current_col int
	var current_string []byte
	var current_int int

	for current_calculus, length := range tab_len{
		for range length{
			for i:= range nb_lines-1{
				if lines[i][current_col] != ' '{
					current_string = append(current_string, lines[i][current_col])
				}
			}

			current_int, _ = strconv.Atoi(string(current_string))
			if last_line[current_calculus] == "*"{
				tab_tot[current_calculus] = tab_tot[current_calculus] * current_int
			}else{
				tab_tot[current_calculus] = tab_tot[current_calculus] + current_int
			}

			current_col++
			current_string = current_string[:0]
		}
		
		current_col++

	}

	

	for _,e :=range tab_tot{
		total = total + e
	}

	return total
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}