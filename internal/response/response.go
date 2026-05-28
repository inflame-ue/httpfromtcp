package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/inflame-ue/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusOK          StatusCode = 200
	StatusBadRequest  StatusCode = 400
	StatusServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	switch statusCode {
	case StatusOK:
		msg := "HTTP/1.1 200 OK\r\n"
		_, err := w.Write([]byte(msg))
		if err != nil {
			return err
		}
	case StatusBadRequest:
		msg := "HTTP/1.1 400 Bad Request\r\n"
		_, err := w.Write([]byte(msg))
		if err != nil {
			return err
		}
	case StatusServerError:
		msg := "HTTP/1.1 500 Internal Server Error\r\n"
		_, err := w.Write([]byte(msg))
		if err != nil {
			return err
		}
	default:
		msg := fmt.Sprintf("HTTP/1.1 %v \r\n", statusCode)
		_, err := w.Write([]byte(msg))
		if err != nil {
			return err
		}
	}
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	hdrs := headers.NewHeaders()

	hdrs["content-length"] = strconv.Itoa(contentLen)
	hdrs["connection"]     = "close"
	hdrs["content-type"]   = "text/plain"

	return hdrs
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for k, v := range headers {
		header := fmt.Sprintf("%v: %v\r\n", k, v)
		_, err := w.Write([]byte(header))
		if err != nil {
			return err
		}
	}
	w.Write([]byte("\r\n"))
	return nil
}
