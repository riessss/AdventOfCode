package main

import (
    "fmt"
    "io"
    "strings"
    "strconv"
    "net/http"
)

func ReadInstruction(instruction string) (int, []int, []int) {
    var action int 
    instructionSlice := strings.Split(instruction," ")
    if instructionSlice[0] == "toggle" {
        action = 2
    }
    if instructionSlice[1] == "off" {
        action = 0
    }
    if instructionSlice[1] == "on" {
        action = 1
    }

    c1String := instructionSlice[len(instructionSlice)-3]
    c2String := instructionSlice[len(instructionSlice)-1]

    coordinate1 := strings.Split(c1String, ",")
    coordinate2 := strings.Split(c2String, ",")

    x1, _ := strconv.Atoi(coordinate1[0])
    y1, _ := strconv.Atoi(coordinate1[1])
    x2, _ := strconv.Atoi(coordinate2[0])
    y2, _ := strconv.Atoi(coordinate2[1])

    return action, []int{x1, y1}, []int{x2, y2}
}

func FollowInstruction(grid [1000][1000]int, action int, coordinate1, coordinate2 []int) [1000][1000]int {
    x1, y1 := coordinate1[0], coordinate1[1]
    x2, y2 := coordinate2[0], coordinate2[1]

    for i := x1; i <= x2; i++ {
        for j := y1; j <= y2; j++ {
            
            if action == 0 {
                grid[i][j] = 0
            }

            if action == 1 {
                grid[i][j] = 1
            }

            if action == 2 {
                if grid[i][j] == 1 {
                    grid[i][j] = 0
                } else {
                    grid[i][j] = 1
                }
            }

        }
    }
    return grid
}

func SwitchLights(instructions string) [1000][1000]int {
    var grid [1000][1000]int
    
    instructionsList := strings.Split(instructions,"\n")
    for _, instruction := range instructionsList {
        
        if instruction == "" {
            continue
        }
    
        action, coordinate1, coordinate2 := ReadInstruction(string(instruction))
        
        grid = FollowInstruction(grid, action, coordinate1, coordinate2)
        
    }

    return grid
}

func GetPuzzle() []byte {
    client := http.Client{}

    req, err := http.NewRequest("GET", "https://adventofcode.com/2015/day/6/input", nil)
    if err != nil {
        fmt.Println(err)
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

    return body
}

func CountLights(grid [1000][1000]int) int {
    count := 0
    for i := 0; i <len(grid); i++ {
        for j := 0; j < len(grid[i]); j++ {
            count += grid[i][j]
        }
    }
    return count
}

func main() {
    puzzle := GetPuzzle()
    answer := SwitchLights(string(puzzle))
    count := CountLights(answer)
    fmt.Println(count)
}
