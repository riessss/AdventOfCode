package main

import "testing"

func TestIsNiceString(t *testing.T) {
    var tests = []struct {
        input string
        want bool
    }{
        {"ugknbfddgicrmopn", true},
        {"aaa", true},
        {"jchzalrnumimnmhp", false},
        {"haegwjzuvuyypxyu", false},
        {"dvszwmarrgswjxmb", false},
    }

    for _, tt := range tests {
        t.Run(tt.input, func(t *testing.T) {
            ans := IsNiceString(tt.input)
            if ans != tt.want {
                t.Errorf("got %t, want %t", ans, tt.want)
            }
        })
    }
}

