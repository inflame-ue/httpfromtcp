package server

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/inflame-ue/httpfromtcp/internal/request"
	"github.com/inflame-ue/httpfromtcp/internal/response"
)

type Server struct {
	Running  atomic.Bool
	Listener net.Listener
	Handler Handler
}

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		return &Server{}, fmt.Errorf("err: failed to initiliaze a listener on port %v", port)
	}

	server := Server{
		Running:  atomic.Bool{},
		Listener: listener,
		Handler: handler,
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
	
	req, err := request.RequestFromReader(conn)
	if err != nil {
		handlerError := &HandlerError{
					StatusCode: response.StatusBadRequest,
					Message:    err.Error(),
				}
		handlerError.Write(conn)
		return
	}

	handlerBuf := bytes.NewBuffer([]byte{})
	handlerError := s.Handler(handlerBuf, req)
	if handlerError != nil {
		handlerError.Write(conn)
		return
	}

	err = response.WriteStatusLine(conn, response.StatusOK)
	if err != nil {
		log.Printf("error writing the status line: %v", err)
		return
	}

	hdrs := response.GetDefaultHeaders(len(handlerBuf.Bytes()))
	err = response.WriteHeaders(conn, hdrs)
	if err != nil {
		log.Printf("error writing the default headers: %v", err)
		return
	}

	_, err = conn.Write(handlerBuf.Bytes())
	if err != nil {
		log.Printf("error writing the handler response body: %v", err)
		return
	}
}
