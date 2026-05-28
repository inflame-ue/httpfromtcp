package main

import (
	"fmt"
	"log"
	"net"

	"github.com/inflame-ue/httpfromtcp/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("failed to listen on port :42069 via TCP")
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("failed to accepct connection: %v", err)
		}
		fmt.Println("accepted connection")

		req, err := request.RequestFromReader(conn)
		if err != nil {
			log.Printf("err: %v", err)
		}
		fmt.Println("Request line:")
		fmt.Printf("- Method: %v\n", req.RequestLine.Method)
		fmt.Printf("- Target: %v\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %v\n", req.RequestLine.HttpVersion)

		fmt.Println("Headers:")
		for k, v := range req.Headers {
			fmt.Printf("- %v: %v\n", k, v)
		}

		fmt.Println("Body:")
		fmt.Printf("%s\n", req.Body)
		
		fmt.Println("closed connection")
	}
}
