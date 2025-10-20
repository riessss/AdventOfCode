package main

import "testing"

func TestHash(t *testing.T) {
    var tests = []struct {
        input string
        want string
    }{
        {"abcdef", "609043"},
        {"pqrstuv", "1048970"},
    }

    for _, tt := range tests {
        t.Run(tt.input, func(t *testing.T) {
            ans := Hash(tt.input)
            if ans != tt.want {
                t.Errorf("got %s, want %s", ans, tt.want)
            }
        })
    }
}
