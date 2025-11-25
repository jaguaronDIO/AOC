package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed example.txt
var inputDay string

func energize_tiles(state_matrix []string, energy_matrix [][]int, line, column, nb_line, nb_col int, direction string){
	if energy_matrix[line][column] == 1{
		fmt.Println(line, column)
		return
	}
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

		 energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, direction)

	} else if state_matrix[line][column] == '/'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up")
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down")
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right")
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left")
		}

	} else if state_matrix[line][column] == '\\'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down")
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up")
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left")
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right")
		}

	} else if state_matrix[line][column] == '|'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up")
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down")
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up")
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down")
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "up")
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "down")
		}

	} else if state_matrix[line][column] == '-'{

		if direction == "right" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right")
		} else if direction == "left" {
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left")
		} else if direction == "up"{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right")
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left")
		} else{
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "right")
			energize_tiles(state_matrix, energy_matrix, line, column, nb_line, nb_col, "left")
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
	energize_tiles(state_matrix, energy_matrix, 0, 0, nb_line, nb_col, "right")
	var sol = 0

	for _, line := range energy_matrix{
		for _, e := range line{
			if e == 1 {
				sol++
			}
		}
	}
	fmt.Println(sol)
}