package day16

import (
	_ "embed"
	"fmt"
	"math"
	"strings"
	"strconv"
)

//go:embed input.txt
var inputDay string

func energize_tiles(state_matrix []string, energy_matrix [][]int, line, column, nb_line, nb_col int, direction string, mem_dic map[string]int){
	if mem_dic[direction + "|" + strconv.Itoa(line) + "|" + strconv.Itoa(column)] == 1{
		return
	}

	if column >= nb_col || column < 0 || line >= nb_line || line < 0{
		return
	}

	mem_dic[direction + "|" + strconv.Itoa(line) + "|" + strconv.Itoa(column)] = 1
	energy_matrix[line][column] = 1

	if state_matrix[line][column] == '.'{
		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column+1, nb_line, nb_col, direction, mem_dic)
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column-1, nb_line, nb_col, direction, mem_dic)
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line-1, column, nb_line, nb_col, direction, mem_dic)
		} else{
			energize_tiles(state_matrix, energy_matrix, line+1, column, nb_line, nb_col, direction, mem_dic)
		}

	} else if state_matrix[line][column] == '/'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line-1, column, nb_line, nb_col, "up", mem_dic)
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line+1, column, nb_line, nb_col, "down", mem_dic)
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column+1, nb_line, nb_col, "right", mem_dic)
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column-1, nb_line, nb_col, "left", mem_dic)
		}

	} else if state_matrix[line][column] == '\\'{

		if direction == "right" {

			energize_tiles(state_matrix, energy_matrix, line+1, column, nb_line, nb_col, "down", mem_dic)
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line-1, column, nb_line, nb_col, "up", mem_dic)
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column-1, nb_line, nb_col, "left", mem_dic)
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column+1, nb_line, nb_col, "right", mem_dic)
		}

	} else if state_matrix[line][column] == '|'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line-1, column, nb_line, nb_col, "up", mem_dic)
			energize_tiles(state_matrix, energy_matrix, line+1, column, nb_line, nb_col, "down", mem_dic)
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line-1, column, nb_line, nb_col, "up", mem_dic)
			energize_tiles(state_matrix, energy_matrix, line+1, column, nb_line, nb_col, "down", mem_dic)
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line-1, column, nb_line, nb_col, "up", mem_dic)
		} else{
			energize_tiles(state_matrix, energy_matrix, line+1, column, nb_line, nb_col, "down", mem_dic)
		}

	} else if state_matrix[line][column] == '-'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column+1, nb_line, nb_col, "right", mem_dic)
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column-1, nb_line, nb_col, "left", mem_dic)
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column+1, nb_line, nb_col, "right", mem_dic)
			energize_tiles(state_matrix, energy_matrix, line, column-1, nb_line, nb_col, "left", mem_dic)
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column+1, nb_line, nb_col, "right", mem_dic)
			energize_tiles(state_matrix, energy_matrix, line, column-1, nb_line, nb_col, "left", mem_dic)
		}

	} else {
		fmt.Println("erreur")
		return
	}
	
	
}

func count_energized(energy_matrix [][]int) int{
	var sol = 0

	for _, line := range energy_matrix{
		for _, e := range line{
			if e > 0 {
				sol++
			}
		}
	}
	return sol
}

func reset_energy_matrix(energy_matrix [][]int){
	for _, line := range energy_matrix{
		for i := range line{
			line[i] = 0
		}
	}
}

func part1(inputDay string) int{

	var input = strings.TrimSuffix(inputDay, "\n")
	var state_matrix = strings.Split(input, "\n")
	var nb_line = len(state_matrix)
	var nb_col = len(state_matrix[0])
	energy_matrix := make([][]int, nb_line)
	for i := range energy_matrix {
		energy_matrix[i] = make([]int, nb_col)
	}
	mem_dic := make(map[string]int)

	reset_energy_matrix(energy_matrix)
	mem_dic = make(map[string]int)
	energize_tiles(state_matrix, energy_matrix, 0, 0, nb_line, nb_col, "right", mem_dic)
	return count_energized(energy_matrix)
}

func part2(inputDay string) int{

	var input = strings.TrimSuffix(inputDay, "\n")
	var state_matrix = strings.Split(input, "\n")
	var nb_line = len(state_matrix)
	var nb_col = len(state_matrix[0])
	energy_matrix := make([][]int, nb_line)
	for i := range energy_matrix {
		energy_matrix[i] = make([]int, nb_col)
	}
	mem_dic := make(map[string]int)

	var sol = 0

	for i := range nb_line{
		reset_energy_matrix(energy_matrix)
		mem_dic = make(map[string]int)
		energize_tiles(state_matrix, energy_matrix, i, 0, nb_line, nb_col, "right", mem_dic)
		sol = int(math.Max(float64(count_energized(energy_matrix)), float64(sol)))
	}

	for i := range nb_line{
		reset_energy_matrix(energy_matrix)
		mem_dic = make(map[string]int)
		energize_tiles(state_matrix, energy_matrix, i, nb_col-1, nb_line, nb_col, "left", mem_dic)
		sol = int(math.Max(float64(count_energized(energy_matrix)), float64(sol)))
	}

	for i := range nb_col{
		reset_energy_matrix(energy_matrix)
		mem_dic = make(map[string]int)
		energize_tiles(state_matrix, energy_matrix, 0, i, nb_line, nb_col, "down", mem_dic)
		sol = int(math.Max(float64(count_energized(energy_matrix)), float64(sol)))
	}

	for i := range nb_col{
		reset_energy_matrix(energy_matrix)
		mem_dic = make(map[string]int)
		energize_tiles(state_matrix, energy_matrix, nb_line-1, i, nb_line, nb_col, "up", mem_dic)
		sol = int(math.Max(float64(count_energized(energy_matrix)), float64(sol)))
	}


	return sol
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}