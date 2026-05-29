package server

import (
	"errors"
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/inflame-ue/httpfromtcp/internal/request"
	"github.com/inflame-ue/httpfromtcp/internal/response"
)

type Handler func(w *response.Writer, req *request.Request)

type Server struct {
	Running  atomic.Bool
	Listener net.Listener
	Handler  Handler
}

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		return &Server{}, fmt.Errorf("err: failed to initiliaze a listener on port %v", port)
	}

	server := Server{
		Running:  atomic.Bool{},
		Listener: listener,
		Handler:  handler,
	}
	server.Running.Store(true)

	go server.listen()

	return &server, nil
}

func (s *Server) Close() error {
	if !s.Running.Load() {
		return errors.New("err: cannot close connection on a server that is not actively running")
	}
	s.Running.Store(false)

	err := s.Listener.Close()
	if err != nil {
		return errors.New("err: failed to close the listener")
	}

	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.Listener.Accept()

		if !s.Running.Load() {
			return
		}

		if err != nil {
			log.Printf("error accepting a connection: %v", err)
			continue
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	writer := response.NewWriter(conn)

	req, err := request.RequestFromReader(conn)
	if err != nil {
		err := writer.WriteStatusLine(response.StatusBadRequest)
		if err != nil {
			log.Printf("failed to write the status line: %v", err)
			return
		}

		body := `<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`
		hdrs := response.GetDefaultHeaders(len(body))
		hdrs.Set("content-type", "text/html")
		err = writer.WriteHeaders(hdrs)
		if err != nil {
			log.Printf("failed to write headers: %v", err)
			return
		}

		_, err = writer.WriteBody([]byte(body))
		if err != nil {
			log.Printf("failed to write body: %v", err)
			return
		}

		return
	}

	s.Handler(writer, req)
}
