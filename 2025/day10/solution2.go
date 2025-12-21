package main

import (
	"maps"
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)
 
type node struct{
	button, indicator_light int
}

//go:embed input.txt
var inputDay string

func button_to_int(button string) int{
	var len_button = len(button)
	var indices = strings.Split(button[1:len_button-1], ",")
	var button_int, current_int int 
	for _, e := range indices{
		current_int, _ = strconv.Atoi(e)
		button_int += int(math.Pow(float64(2), float64(current_int)))
	}

	return button_int
}

func indicator_light_to_int(indicator_light string) int {
	var len_indicator_light = len(indicator_light)
	var without_brackets = indicator_light[1:len_indicator_light-1]
	var indicator_light_int int 
	for i, e := range without_brackets{
		if e == '#'{
			indicator_light_int += int(math.Pow(float64(2), float64(i)))
		}
	}

	return indicator_light_int
}

func fewest_presses(indicator_light int, buttons []int) []map[int]int {
	var file []node 
	var current_node, previous_node node
	var mem = make(map[node]map[int]int)
	file = append(file, current_node)
	mem[current_node] = make(map[int]int)
	mem[current_node][0] = 1

	var possibility_list []map[int]int

	for len(file) > 0{
		current_node = file[0]
		previous_node = current_node
		current_node.indicator_light = current_node.button^current_node.indicator_light
		mem[current_node] = make(map[int]int)
		maps.Copy(mem[current_node], mem[previous_node])
		if current_node.indicator_light == indicator_light{
			possibility_list = append(possibility_list, mem[current_node]) 
		}
		file = file[1:]
		previous_node = current_node
		
		for _, e := range buttons{
			current_node.button = e
			if _, ok := mem[current_node]; !ok{
				file = append(file, current_node)
				mem[current_node] = make(map[int]int)
				maps.Copy(mem[current_node], mem[previous_node])
				mem[current_node][current_node.button]++
			}
		}
	}

	return possibility_list
}


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var line_split []string

	var buttons []int

	var indicator_light, len_line_split, total int

	for _, line := range lines{
		line_split = strings.Fields(line)
		indicator_light = indicator_light_to_int(line_split[0])
		len_line_split = len(line_split)
		for i := 1; i < len_line_split-1; i++{
			buttons = append(buttons, button_to_int(line_split[i]))
		}

		var best_buttons map[int]int
		var best_number_presses = 100000
		var tmp int

		var aled = fewest_presses(indicator_light, buttons)

		for _, v := range aled{
			tmp = 0
			for _, v2 := range v {
				tmp += v2
			}
			if tmp < best_number_presses{
				best_buttons = v
				best_number_presses = tmp
			}
		}

		for _, v := range best_buttons{
			total += v
		}

		buttons = buttons[:0]
	}
	return total
}

func joltage_to_tab(joltage string) []int {
	var len_joltage = len(joltage)
	var without_brackets = joltage[1:len_joltage-1]
	var joltage_tab []int 
	var current_int int
	var joltage_split = strings.Split(without_brackets, ",")
	for _, e := range joltage_split{
		current_int, _ = strconv.Atoi(e)
		joltage_tab = append(joltage_tab, current_int)
	}

	return joltage_tab
}

func joltage_to_key(joltage []int) string{
	var string_jolt string
	for _, e := range joltage{
		string_jolt += fmt.Sprint(e)
		string_jolt += "|"
	}
	return string_jolt
}

func all_less_than_zeroes(joltage []int) bool{
	for _, e := range joltage{
		if e > 0{
			return false
		}
	}
	return true
}

func fewest_joltage_presses(joltage []int, buttons []int, mem map[string]int) int{
	var joltage_copy = make([]int, len(joltage))
	copy(joltage_copy, joltage)	

	var joltage_key = joltage_to_key(joltage_copy) 
	if v, ok := mem[joltage_key]; ok {
		return v
	}
	if all_less_than_zeroes(joltage_copy){
		mem[joltage_key] = 0
		return mem[joltage_key]
	}

	var fp_input int
	for i, e := range joltage_copy{
		if e%2 != 0{
			fp_input += int(math.Pow(float64(2), float64(i)))
		}
	}

	var fp = fewest_presses(fp_input, buttons)

	var best_sol = 10000
	var tot_fp int 

	var tmp int 

	for _, fp_map:=range fp{


		for k,v := range fp_map{
			for i := range joltage_copy{
				joltage_copy[i] -= v*(int(math.Pow(float64(2), float64(i)))&k)/int(math.Pow(float64(2), float64(i)))
			}
		}

		for i := range joltage_copy{
			joltage_copy[i] /= 2
		}

		tot_fp = 0 

		for _,v := range fp_map{
			tot_fp += v
		}

		tmp = 2*fewest_joltage_presses(joltage_copy, buttons, mem) + tot_fp
		if tmp < best_sol{
			best_sol = tmp
		}
		copy(joltage_copy, joltage)	
	}

	mem[joltage_key] = best_sol
	return mem[joltage_key]
}

func part2(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var line_split []string

	var buttons []int
	var joltage []int

	var len_line_split, total int
	var mem map[string]int

	for _, line := range lines{
		line_split = strings.Fields(line)
		len_line_split = len(line_split)
		joltage = joltage_to_tab(line_split[len_line_split-1])
		for i := 1; i < len_line_split-1; i++{
			buttons = append(buttons, button_to_int(line_split[i]))
		}
		mem = make(map[string]int)
		total += fewest_joltage_presses(joltage, buttons, mem)
		buttons = buttons[:0]
	}
	return total
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}