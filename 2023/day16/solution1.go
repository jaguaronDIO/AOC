package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var inputDay string

func energize_tiles(state_matrix []string, energy_matrix [][]int, line, column, nb_line, nb_col int, direction string, mem_dic map[string]int){
	if mem_dic[direction + "|" + string(line) + "|" + string(column)] == 1{
		return
	}

	mem_dic[direction + "|" + string(line) + "|" + string(column)] = 1
	energy_matrix[line][column] = 1

	if direction == "right" {
		column++
	} else if direction == "left" {
		column--
	} else if direction == "up"{
		line--
	} else{
		line++
	}

	if column >= nb_col || column < 0 || line >= nb_line || line < 0{
		return
	}

	if state_matrix[line][column] == '.'{

		 energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, direction, mem_dic)

	} else if state_matrix[line][column] == '/'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up", mem_dic)
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down", mem_dic)
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right", mem_dic)
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left", mem_dic)
		}

	} else if state_matrix[line][column] == '\\'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down", mem_dic)
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up", mem_dic)
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left", mem_dic)
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right", mem_dic)
		}

	} else if state_matrix[line][column] == '|'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up", mem_dic)
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down", mem_dic)
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up", mem_dic)
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down", mem_dic)
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up", mem_dic)
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down", mem_dic)
		}

	} else if state_matrix[line][column] == '-'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right", mem_dic)
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left", mem_dic)
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right", mem_dic)
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left", mem_dic)
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right", mem_dic)
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left", mem_dic)
		}

	} else {
		fmt.Println("erreur")
		return
	}
	
	
}

func main(){
	var input = strings.TrimSuffix(inputDay, "\n")
	var state_matrix = strings.Split(input, "\n")
	var nb_line = len(state_matrix)
	var nb_col = len(state_matrix[0])
	energy_matrix := make([][]int, nb_line)
	for i := range energy_matrix {
		energy_matrix[i] = make([]int, nb_col)
	}

	mem_dic := make(map[string]int)
	if state_matrix[0][0] == '\\' || state_matrix[0][0] == '|'{
		energize_tiles(state_matrix, energy_matrix, 0, 0, nb_line, nb_col, "down", mem_dic)
	} else if state_matrix[0][0] == '-' || state_matrix[0][0] == '.'{
		energize_tiles(state_matrix, energy_matrix, 0, 0, nb_line, nb_col, "right", mem_dic)
	}

	var sol = 0

	for _, line := range energy_matrix{
		for _, e := range line{
			if e > 0 {
				sol++
			}
		}
	}
	fmt.Println(sol)
}