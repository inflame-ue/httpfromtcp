package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		log.Fatal("failed to resolve UDP address")
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Fatal("failed to dial a UDP connection")
	}
	defer conn.Close()

	stdinReader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")

		line, err := stdinReader.ReadString(byte('\n'))
		if err != nil {
			log.Printf("failed to read line: %v", err)
		}

		_, err = conn.Write([]byte(line))
		if err != nil {
			log.Printf("failed to write to UDP conn: %v", err)
		}
	}
}
