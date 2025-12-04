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
	var grid = strings.Split(input, "\n")
	var neighbor_number, total int
	var nb_lines = len(grid)
	var nb_col = len(grid[0])

	for i_line, line := range grid{
		for j_col, element := range line{
			if element == '@'{
				neighbor_number = 0
				for i:=-1; i<=1;i++{
					for j:=-1; j<=1;j++{
						if i_line+i < nb_lines && i_line+i >= 0 && j_col+j<nb_col && j_col+j>=0 {
							if !(i == 0 && j == 0) && (grid[i_line+i][j_col+j]=='@'){
								neighbor_number++
							}
						}
					}
				}
				if neighbor_number < 4{
					total++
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