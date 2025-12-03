package main

import (
	_ "embed"
	"fmt"
	"strings"
	"slices"
)

//go:embed input.txt
var inputDay string


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var banks = strings.Split(input, "\n")
	var len_bank = len(banks[0])
	bank_tab := make([]int, len_bank)
	var max = 0
	var actual_battery = 0
	var i_max = 0
	var total = 0
	var bank_number int

	for _, bank := range banks {
		for i := range bank {
			actual_battery = int(bank[i]-'0')
			bank_tab[i] = actual_battery
			if actual_battery > max{
				i_max = i 
				max = actual_battery
			}
		}

		if i_max == len_bank-1{
			bank_number = slices.Max(bank_tab[:i_max])*10 + max
			total = total + bank_number
		} else{
			bank_number = max*10 + slices.Max(bank_tab[i_max+1:])
			total = total + bank_number
		}

		i_max = 0
		max = 0

	}
	return total
}

func part2(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var banks = strings.Split(input, "\n")
	var len_bank = len(banks[0])
	bank_tab := make([]int, len_bank)
	var max = 0
	var actual_battery = 0
	var i_max = 0
	var total = 0
	var bank_number int

	for _, bank := range banks {
		for i := range bank {
			actual_battery = int(bank[i]-'0')
			bank_tab[i] = actual_battery
			if actual_battery > max{
				i_max = i 
				max = actual_battery
			}
		}

		if i_max == len_bank-1{
			bank_number = slices.Max(bank_tab[:i_max])*10 + max
			total = total + bank_number
		} else{
			bank_number = max*10 + slices.Max(bank_tab[i_max+1:])
			total = total + bank_number
		}

		i_max = 0
		max = 0

	}
	return total
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}