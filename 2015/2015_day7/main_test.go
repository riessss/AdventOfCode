package main

import (
    "testing"
)

testInput := "123 -> x
456 -> y
x AND y -> d
x OR y -> e
x LSHIFT 2 -> f
y RSHIFT 2 -> g
NOT x -> h
NOT y -> i"

testMap := map[string]string{
    "x": "123",
    "y": "456",
    "d": "x AND y",
    "e": "x OR y",
    "f": "x LSHIFT 2",
    "g": "y RSHIFT 2",
    "h": "NOT x",
    "i": "NOT y",
}

func TestMakeMap(t *testing.T) {
    got := MakeMap(testInput)
    if got != testResult {
        t.Errorf("Got: %v, want: %v", got, testMap)
    }
}

// Somewhere a ReadValue function

func TestFindEnds() {
    var test struct{
        inputMap map[string]string, begin string,
        answer []string 
    } {
        {testMap, ""}
        {testMap, "f", "x"},
        {testMap, "g", "y"}
        {testMap, "h", "x"},
        {testMap, "i", "y"},
    }
}

func TestCircuit() {

}
