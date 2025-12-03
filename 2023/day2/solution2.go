package main

import (
	_ "embed"
	"fmt"
	"strings"
	"math"
)

//go:embed input.txt
var inputDay string

func part1(inputDay string) int{

	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")

	var two_parts []string
	var game_parts []string
	var cube_info []string

	var desc string 
	var num int

	var r_sup = 12
	var g_sup = 13
	var b_sup = 14 

	var r int
	var g int
	var b int 

	var good bool

	var res = 0 

	for i, line := range lines {
		two_parts = strings.Split(line, ": ")
		game_parts = strings.Split(two_parts[1], "; ")
		good = true
		for _, part := range game_parts{
			r = 0
			g = 0
			b = 0
			cube_info = strings.Split(part, ", ")
			for _, info := range cube_info{
				fmt.Sscanf(info, "%d %s", &num, &desc)
				if desc == "red" {
					r = r + num
				}
				if desc == "blue" {
					b = b+num
				} 
				if desc == "green" {
					g = g+num
				}
			}
			if r > r_sup || b > b_sup || g > g_sup{
			good = false
		} 
		}
		if good{
			res = res + i + 1
		}
	}
	return res
}

func part2(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")

	var two_parts []string
	var game_parts []string
	var cube_info []string

	var desc string 
	var num int

	var r int
	var g int
	var b int 

	var res = 0 

	for _, line := range lines {
		two_parts = strings.Split(line, ": ")
		game_parts = strings.Split(two_parts[1], "; ")
		r = 0
		g = 0
		b = 0
		for _, part := range game_parts{
			cube_info = strings.Split(part, ", ")
			for _, info := range cube_info{
				fmt.Sscanf(info, "%d %s", &num, &desc)
				if desc == "red" {
					r = int(math.Max(float64(r), float64(num)))
				}
				if desc == "blue" {
					b = int(math.Max(float64(b), float64(num)))
				} 
				if desc == "green" {
					g = int(math.Max(float64(g), float64(num)))
				}
			}
		}
		res = res + r*b*g
	}
	return res
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}
