package main

import "testing"

func TestPaperPerPresent(t *testing.T) {
    var tests = []struct {
        input string
        want int
    }{
        {"2x3x4", 58},
        {"1x1x10", 43},
    }

    for _, tt := range tests {
        t.Run(tt.input, func(t *testing.T) {
            ans := PaperPerPresent(tt.input)
            if ans != tt.want {
                t.Errorf("PaperPerPresent(%v) = %v; want %v",
                    tt.input, ans, tt.want)
            }
        })
    }
}
