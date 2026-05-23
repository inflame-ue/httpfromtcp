package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	filename := "messages.txt"

	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("failed to read the file: %v", filename)
	}
	defer file.Close()

	current := ""
	for {
		buf := make([]byte, 8)
		
		_, err := file.Read(buf)
		if err != nil {
			break
		}

		parts := strings.Split(string(buf), "\n")
		current += parts[0]
		if len(parts) < 2 {
			continue
		}
		
		fmt.Printf("read: %s\n", current)
		current = parts[1]
	}
}
