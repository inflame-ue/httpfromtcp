package server

import (
	"fmt"
	"io"

	"github.com/inflame-ue/httpfromtcp/internal/request"
	"github.com/inflame-ue/httpfromtcp/internal/response"
)

type Handler func(w io.Writer, req *request.Request) *HandlerError

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

func (hErr *HandlerError) WriteHandlerError(w io.Writer) error {
	err := response.WriteStatusLine(w, hErr.StatusCode)
	if err != nil {
		return err
	}

	hdrs := response.GetDefaultHeaders(len(hErr.Message))
	err = response.WriteHeaders(w, hdrs)
	if err != nil {
		return err
	}

	_, err = w.Write([]byte(hErr.Message))
	if err != nil {
		return fmt.Errorf("error writing the errors message to body: %v", err)
	}

	return nil
}
