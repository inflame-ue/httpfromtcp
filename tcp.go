package main

import (
	"net"
	"strings"
)

func getLinesChannel(conn net.Conn) <-chan string {
	lines := make(chan string)

	go func() {
		current := ""
		for {
			buf := make([]byte, 8)

			_, err := conn.Read(buf)
			if err != nil {
				// make sure to close the channel
				close(lines)
				return
			}

			parts := strings.Split(string(buf), "\n")
			current += parts[0]
			if len(parts) < 2 {
				continue
			}

			lines <- current
			current = parts[1]
		}
	}()

	return lines
}
