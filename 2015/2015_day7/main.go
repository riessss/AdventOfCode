package main

import (
    "fmt"
    "net/http"
    "io"
    "strings"
)

type instruction struct {
    inputs []string
    output string
    fn func(...uint16) uint16

func makeMap(input string) map[string]string {

    instructionsArray := strings.Split(input, "\n")
    instructionsArray = instructionsArray[:len(instructionsArray)-1]

    instructionsMap := make(map[string]string)

    for _, instruction := range instructionsArray {

        split := strings.Split(instruction, "->")

        val := split[0]
        switch {
        case strings.Contains(val, "AND"):
            val = strings.ReplaceAll(val, "AND", "&&")
        case strings.Contains(val, "OR"):
            val = strings.ReplaceAll(val, "OR", "||")
        case strings.Contains(val, "NOT"):
            val = strings.ReplaceAll(val, "NOT", "!")
        case strings.Contains(val, "LSHIFT"):
            val = strings.ReplaceAll(val, "LSHIFT", "<<")
        case strings.Contains(val, "RSHIFT"):
            val = strings.ReplaceAll(val, "RSHIFT", ">>")
        default:
            val = val
        }
        instructionsMap[split[1]] = val
    }

    return instructionsMap
}

func Calculate(instructions map[string]string, wire string, memo map[string]uint16) uint16 {
    instruction := instructions[wire]
    var ins []uint16

    for i, input := range {

    }

}

func GetPuzzle() string {
    client := &http.Client{}

    req, err := http.NewRequest(
        "GET",
        "https://adventofcode.com/2015/day/7/input",
        nil,
    )
    if err != nil {
        fmt.Print(err)
    }

    req.Header.Add("Cookie", "session=53616c7465645f5f484b9e50e6097a1e8f67bdd6daaa9a723512be61ce862196e5148dd02508fd7544f3ebd52292fb19b39cd4c82114a7743f9a59ee6725794c")

    resp, err := client.Do(req)
    if err != nil {
        fmt.Println(err)
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        fmt.Println(err)
    }

    return string(body)
}

func main() {
    puzzle := GetPuzzle()
    instructions := make(map[string]action
    instructions := makeMap(puzzle)

    // part 1
    memo := map[string]uint16{}
    a := Calculate(instructions, "a", memo)
    fmt.Println(a)

    // part 2
    memo = map[string]uint16{
        "b": a,
    }
    fmt.Println(Calculate(instructions, "a", memo))

    fmt.Println(instruction)
}

