package main

import (
    "strings"
    "net/http"
    "log"
    "fmt"
    "io"
)

func MoreThanThreeVowels(input string) bool {
    vowelCount := 0
    for _, letter := range input {
        if strings.ContainsAny(string(letter), "aeuio") {
            vowelCount += 1
        }

        if vowelCount == 3 {
            return true
        }
    }
    return false
}

func HasDoubleLetter(input string) bool {
    var previousLetter string
    for _, letter := range input {
        if previousLetter == string(letter) {
            return true
        }
        previousLetter = string(letter)
    }
    return false
}

func ContainsAbCdPqXy(input string) bool {
    switch {
        case strings.Contains(input, "ab"):
            return false
        case strings.Contains(input, "cd"):
            return false
        case strings.Contains(input, "pq"):
            return false
        case strings.Contains(input, "xy"):
            return false
        default:
            return true
    }
}

func IsNiceString(input string) bool {
    //Checks and returns false if any of the statements is false
    if (
        !MoreThanThreeVowels(input) ||
        !HasDoubleLetter(input) ||
        !ContainsAbCdPqXy(input)) {
        return false
    }
    return true
}

func GetInput() string {
    client := &http.Client{}

    req, err := http.NewRequest(
        "GET",
        "https://adventofcode.com/2015/day/5/input",
        nil,
    )
    if err != nil {
        log.Fatal(err)
    }

    req.Header.Add(
        "Cookie",
        "session=[cookie]")

    resp, err := client.Do(req)
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        log.Fatal(err)
    }
    return string(body)
}

func main() {
    input := GetInput()
    inputArray := strings.Split(input, "\n")

    var count int
    for _, input := range inputArray {
        if IsNiceString(input) {
            count += 1
        }
    }
    fmt.Println(count)
}
