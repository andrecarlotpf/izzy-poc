package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func main() {
	s := "admin|8c6976e5b5410415bde908bd4dee15dfb167a9c873fc4bb8a81f6f2ab448a918"
	h := sha256.New()

	h.Write([]byte(s))
	bs := h.Sum(nil)

	fmt.Println(hex.EncodeToString(bs))

}
