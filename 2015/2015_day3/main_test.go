package main

import "testing"

func TestNumberOfHouses(t *testing.T) {
    var tests = []struct {
        input string
        want int
    }{
        {">", 2},
        {"^>v<", 4},
        {"^v^v^v^v^v", 2},
    }

    for _, tt := range tests {
        got := NumberOfHouses(tt.input)
        if got != tt.want {
            t.Errorf("Got: %v, Want: %v", got, tt.want)
        }
    }
}
