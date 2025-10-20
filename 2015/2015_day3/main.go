package main

import (
    "net/http"
    "fmt"
    "io"
)


type Coordinate struct {
    x int
    y int
}


func contains(slice []Coordinate, coordinate Coordinate) bool {
    for _, v := range slice {
        if v.x == coordinate.x && v.y == coordinate.y {
            return true
        }
    }
    return false
}


func NewLocation(direction string, currentLocation Coordinate) Coordinate {
    x := currentLocation.x
    y := currentLocation.y
    switch direction {
        case "^":
            return Coordinate{x: x, y: y + 1}
        case ">":
            return Coordinate{x: x + 1, y: y}
        case "v":
            return Coordinate{x: x, y: y - 1}
        case "<":
            return Coordinate{x: x - 1, y: y}
        default:
            return currentLocation
    }
}


func NumberOfHouses(directions string) int {
    var listOfLocations []Coordinate
    currentLocation := Coordinate{x: 0, y: 0}
    listOfLocations = append(listOfLocations, currentLocation)

    for _, direction := range directions {
        newLocation := NewLocation(string(direction), currentLocation)

        // Check if newLocation in listOfLocations
        if !contains(listOfLocations, newLocation) {
            listOfLocations = append(listOfLocations, newLocation)
        }
        currentLocation = newLocation
    }

    // Return the count of number of locations in lisOfdirections
    return len(listOfLocations)
}


func get_puzzle() string {
    client := &http.Client{}

    req, err := http.NewRequest(
        "GET",
        "https://adventofcode.com/2015/day/3/input",
        nil,
    )
    if err != nil {
        fmt.Println(err)
    }

    req.Header.Add(
        "Cookie",
        "session=53616c7465645f5f484b9e50e6097a1e8f67bdd6daaa9a723512be61ce862196e5148dd02508fd7544f3ebd52292fb19b39cd4c82114a7743f9a59ee6725794c")
    resp, err := client.Do(req)
    if err != nil {
        fmt.Println(err)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        fmt.Println(err)
    }

    return string(body)
}


func main() {
    puzzle := get_puzzle()
    solution := NumberOfHouses(puzzle)
    fmt.Println(solution)
}
