package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/inflame-ue/httpfromtcp/internal/headers"
	"github.com/inflame-ue/httpfromtcp/internal/request"
	"github.com/inflame-ue/httpfromtcp/internal/response"
	"github.com/inflame-ue/httpfromtcp/internal/server"
)

const port = 42069

func defaultHandler(w *response.Writer, req *request.Request) {
	const layout = `<html>
  <head><title>%s</title></head>
  <body><h1>%s</h1><p>%s</p></body>
</html>`

	var statusCode response.StatusCode
	var body string

	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		statusCode = response.StatusBadRequest
		body = fmt.Sprintf(layout, "400 Bad Request", "Bad Request", "Your request honestly kinda sucked.")
	case "/myproblem":
		statusCode = response.StatusServerError
		body = fmt.Sprintf(layout, "500 Internal Server Error", "Internal Server Error", "Okay, you know what? This one is on me.")
	default:
		statusCode = response.StatusOK
		body = fmt.Sprintf(layout, "200 OK", "Success!", "Your request was an absolute banger.")
	}

	err := w.WriteStatusLine(statusCode)
	if err != nil {
		log.Print(err)
		return
	}

	hdrs := response.GetDefaultHeaders(len(body))
	hdrs.Set("content-type", "text/html")
	err = w.WriteHeaders(hdrs)
	if err != nil {
		log.Print(err)
		return
	}

	_, err = w.WriteBody([]byte(body))
	if err != nil {
		log.Print(err)
		return
	}
}

func proxyHandler(w *response.Writer, req *request.Request) {
	url := fmt.Sprintf("https://httpbin.org/%s", req.RequestLine.RequestTarget)
	fmt.Printf("URL: %v\n", url)
	resp, err := http.Get(url)
	if err != nil {
		log.Print(err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("Proxy Status Code: %v\n", resp.StatusCode)
	err = w.WriteStatusLine(response.StatusCode(resp.StatusCode))
	if err != nil {
		log.Print(err)
		return
	}

	resp.Header.Del("Content-Length")
	resp.Header.Add("Transfer-Encoding", "chunked")
	resp.Header.Add("Trailer", "X-Content-SHA256, X-Content-Length")
	hdrs := headers.NewHeaders()
	for name, hs := range resp.Header {
		for _, hdr := range hs {
			hdrs.Set(name, hdr)
		}
	}
	err = w.WriteHeaders(hdrs)
	if err != nil {
		log.Print(err)
		return
	}

	var body []byte
	buffer := make([]byte, 1024)
	for {
		n, err := resp.Body.Read(buffer)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			log.Print(err)
			return
		}
		fmt.Printf("number of bytes read: %v\n", n)

		body = append(body, buffer[:n]...)

		_, err = w.WriteChunkedBody(buffer[:n])
		if err != nil {
			log.Print(err)
			return
		}
	}

	_, err = w.WriteChunkedBodyDone()
	if err != nil {
		log.Print(err)
		return
	}

	checksum := sha256.Sum256(body)
	length := strconv.Itoa(len(body))
	hdrs.Set("X-Content-SHA256", fmt.Sprintf("%x", checksum))
	hdrs.Set("X-Content-Length", length)
	err = w.WriteTrailers(hdrs)
	if err != nil {
		log.Print(err)
		return
	}
}

func videoHandler(w *response.Writer, req *request.Request) {
	// this read the whole video file into memory, not efficient!
	video, err := os.ReadFile("assets/vim.mp4")
	if err != nil {
		log.Print(err)
		return
	}

	err = w.WriteStatusLine(response.StatusOK)
	if err != nil {
		log.Print(err)
		return
	}

	hdrs := response.GetDefaultHeaders(len(video))
	hdrs.Set("Content-Type", "video/mp4")
	err = w.WriteHeaders(hdrs)
	if err != nil {
		log.Print(err)
		return
	}

	_, err = w.WriteBody(video)
	if err != nil {
		log.Print(err)
		return
	}
}

func routeHandler(w *response.Writer, req *request.Request) {
	target := req.RequestLine.RequestTarget

	if strings.HasPrefix(target, "/httpbin/") {
		req.RequestLine.RequestTarget = strings.TrimPrefix(target, "/httpbin/")
		proxyHandler(w, req)
	} else if target == "/video" {
		videoHandler(w, req)
	} else {
		defaultHandler(w, req)
	}
}

func main() {
	server, err := server.Serve(port, routeHandler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
