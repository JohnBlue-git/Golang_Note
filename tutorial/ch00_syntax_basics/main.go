package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	fmt.Printf("defaults and named types: port=%d, user=%d\n", DefaultPort, UserID(42))
	fmt.Printf("20°C = %.1f°F\n", fahrenheit(20))
	counter := 0
	increment(&counter)
	fmt.Println("pointer update:", counter)
	fmt.Printf("UTF-8: %d bytes, %d runes\n", byteLength("Go界"), runeLength("Go界"))
	fmt.Printf("control flow: grade=%s, sum=%d\n", classifyScore(92), sumThrough(5))
	fmt.Printf("function value: %d\n", apply(5, makeAdder(3)))

	dir, err := os.MkdirTemp("", "go-notes-syntax-")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			log.Printf("remove temporary directory: %v", err)
		}
	}()

	path := filepath.Join(dir, "example.txt")
	text, err := roundTripFile(path, "file I/O uses ordinary functions")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(text)

	port, err := parsePort("8080")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("parsed port:", port)
}
