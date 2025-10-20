package main

import (
    "fmt"
    "crypto/md5"
    "encoding/hex"
    "strings"
    "strconv"
)

func GetMD5Hash(key string) string {
    hash := md5.Sum([]byte(key))
    return hex.EncodeToString(hash[:])
}

func Hash(firstKey string) string {
    secondKey := 1
    for {
        hashKey := firstKey + strconv.Itoa(secondKey)
        hash := GetMD5Hash(hashKey)

        if strings.HasPrefix(hash, "00000") {
            return strconv.Itoa(secondKey)
        }
        secondKey++
    }
}

func main() {
    fmt.Println(Hash("ckczppom"))
}
