package main

import (
    "testing"
    _ "embed"
)


//go:embed example.txt
var example string

func TestExamplePart1(t *testing.T){
	var expected = 7 
    var res = part1(example)
    if res != expected{
        t.Errorf("Exemple part 1 : expected %d returned %d", expected, res)
    }
}

func TestExamplePart2(t *testing.T){
	var expected = 33 
    var res = part2(example)
    if res != expected{
        t.Errorf("Exemple part 2 : expected %d returned %d", expected, res)
    }
}

func TestInputPart1(t *testing.T){
	var expected = 481 
    var res = part1(inputDay)
    if res != expected{
        t.Errorf("Input part 1 : expected %d returned %d", expected, res)
    }
}

// func TestInputPart2(t *testing.T){
// 	var expected = 0 // 79467 too high, 20115 too low
//     var res = part2(inputDay) 
//     if res != expected{
//         t.Errorf("Input part 2 : expected %d returned %d", expected, res)
//     }
// }