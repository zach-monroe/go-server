package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	f, err := os.Open("text.txt")
	if err != nil {
		log.Fatal("error", "error", err)
	}
	for {
		data := make([]byte, 8)
		n, err := f.Read(data)
		if err != nil {
			log.Default().Fatal()
		}
		fmt.Printf("read: %s\n", string(data[:n]))
	}
}
