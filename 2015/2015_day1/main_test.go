package main

import "testing"

func TestFindFloor(t *testing.T) {
    got := FindFloor(string(")((())"))
    want := 0

    if got != want {
        t.Errorf("Got %d, want %d", got, want)
    }
}
