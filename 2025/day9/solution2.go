package main

import (
	_ "embed"
	"fmt"
	"strings"
	"math"
)

type tile struct{
	line int 
	column int
}

type rectangle struct{
	top_right, down_left tile
}

//go:embed input.txt
var inputDay string


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var red_list []tile
	var current_tile tile

	for _, line := range lines{
		fmt.Sscanf(line, "%d,%d", &current_tile.line, &current_tile.column)
		red_list = append(red_list, current_tile)
	}

	var len_rl = len(red_list)
	var max_surface, current_surface int 
	for i := range len_rl{
		for j := i+1; j <len_rl; j++{
			current_surface = (int(math.Abs(float64(red_list[j].line - red_list[i].line)))+1) * (int(math.Abs(float64(red_list[j].column - red_list[i].column)))+1)
			if current_surface > max_surface{
				max_surface = current_surface
			}
		}
	}
	

	return max_surface
}

func make_rect(tile1, tile2 tile) rectangle{
	var rect rectangle
	rect.down_left.column = min(tile1.column, tile2.column)
	rect.down_left.line = min(tile1.line, tile2.line)
	rect.top_right.column = max(tile1.column, tile2.column)
	rect.top_right.line = max(tile1.line, tile2.line)

	return rect
}

func is_ok(current rectangle, red_list []tile) bool{
	var current_tile_j tile
	var len_red_list = len(red_list)
	var seg rectangle
	for i, current_tile_i := range red_list{
		current_tile_j = red_list[(i+1)%len_red_list]
		seg = make_rect(current_tile_i, current_tile_j)
		if !(seg.down_left.line+1>current.top_right.line || current.down_left.line+1>seg.top_right.line || current.down_left.column+1>seg.top_right.column || seg.down_left.column+1>current.top_right.column){ // n'est pas sur les bords
			return false
		}
	}
	return true
}

func part2(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var red_list []tile
	var current_tile tile

	for _, line := range lines{
		fmt.Sscanf(line, "%d,%d", &current_tile.line, &current_tile.column)
		red_list = append(red_list, current_tile)
	}

	var len_rl = len(red_list)
	var max_surface, current_surface int 
	var current_tile_i, current_tile_j tile
	var current rectangle
	for i := range len_rl{
		for j := i+1; j <len_rl; j++{
			current_tile_i = red_list[i]
			current_tile_j = red_list[j]
			current = make_rect(current_tile_i, current_tile_j)
			current_surface = (int(math.Abs(float64(current_tile_j.line - current_tile_i.line)))+1) * (int(math.Abs(float64(current_tile_j.column - current_tile_i.column)))+1)
			if current_surface > max_surface && is_ok(current, red_list){
				max_surface = current_surface
			}
		}
	}
	
	return max_surface
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}