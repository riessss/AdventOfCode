package main

import (
    "testing"
    "slices"
)

var gridOff = [][]int{{0, 0, 0},{0, 0, 0},{0, 0, 0}}
var gridOn = [][]int{{1, 1, 1},{1, 1, 1},{1, 1, 1}}
var gridSwitch = [][]int{{1, 0, 1},{0, 1, 0},{1, 0, 1}}
var gridSwitched = [][]int{{0, 1, 0},{1, 0, 1},{0, 1, 0}}

func TestSwitchLights(t * testing.T) {
    var tests = []struct {
        grid [][]int
        instructions string
        want [][]int
    }{
        {gridOff, "turn on 0,0 trough 2,2", gridOn},
        {gridOn, "turn off 0,0 trough 2,2", gridOff},
        {gridSwitch, "toggle 0,0 trough 2,2", gridSwitched},
    }

    for _, tt := range tests {
        t.Run(tt.instructions, func(t *testing.T) {
            ans := SwitchLights(tt.grid, tt.instructions)
            if !slices.EqualFunc(ans, tt.want, func(a, b []int) bool {
                return slices.Equal(a, b)
            }) {
                t.Errorf("got %v want %v", ans, tt.want)
            }
        })
    }
}
