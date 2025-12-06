package main

import (
    "testing"
    _ "embed"
)


//go:embed example.txt
var example string

func TestExamplePart1(t *testing.T){
	var expected = 4277556 
    var res = part1(example)
    if res != expected{
        t.Errorf("Exemple part 1 : expected %d returned %d", expected, res)
    }
}

func TestExamplePart2(t *testing.T){
	var expected = 0 
    var res = part2(example)
    if res != expected{
        t.Errorf("Exemple part 2 : expected %d returned %d", expected, res)
    }
}

// func TestInputPart1(t *testing.T){
// 	var expected = 0 
//     var res = part1(inputDay)
//     if res != expected{
//         t.Errorf("Input part 1 : expected %d returned %d", expected, res)
//     }
// }

// func TestInputPart2(t *testing.T){
// 	var expected = 0 
//     var res = part2(inputDay)
//     if res != expected{
//         t.Errorf("Input part 2 : expected %d returned %d", expected, res)
//     }
// }