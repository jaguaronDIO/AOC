package day16

import (
    "testing"
    _ "embed"
)


//go:embed example.txt
var example string

func TestExamplePart1(t *testing.T){
	var expected = 46 
    var res = part1(example)
    if res != expected{
        t.Errorf("Exemple part 1 : expected %d returned %d", expected, res)
    }
}
