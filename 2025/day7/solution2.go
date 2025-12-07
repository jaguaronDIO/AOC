package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var inputDay string

func propagate_beam(manifold []string, line, column, len_lines, len_col int, memdic map[string]bool) int{
	var memdic_entry = fmt.Sprint(line)+"|"+fmt.Sprint(column)
	if line >= len_lines || line < 0 || column >= len_col || column<0 || memdic[memdic_entry] {
		return 0
	}

	memdic[memdic_entry] = true

	if manifold[line][column] == '^'{
		return 1 + propagate_beam(manifold, line, column-1, len_lines, len_col, memdic) + propagate_beam(manifold, line, column+1, len_lines, len_col, memdic)
	}
	
	return propagate_beam(manifold, line+1, column, len_lines, len_col,memdic)
	
}


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var manifold = strings.Split(input, "\n")
	var line, column int
	var len_lines = len(manifold)
	var len_col = len(manifold[0])
	for i, e := range manifold[0]{
		if e == 'S'{
			column = i 
		}
	}
	line = 1

	memdic := make(map[string]bool)

	var tot = propagate_beam(manifold, line, column, len_lines, len_col, memdic)

	return tot
}

func part2(inputDay string) int{
	return 0
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}