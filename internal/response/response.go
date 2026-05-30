package response

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/inflame-ue/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusOK          StatusCode = 200
	StatusBadRequest  StatusCode = 400
	StatusServerError StatusCode = 500
)

type writerState int

const (
	writingStatusLine writerState = iota
	writingHeaders
	writingBody
	writingTrailers
)

type Writer struct {
	dest  io.Writer
	state writerState
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{dest: w}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != writingStatusLine {
		return errors.New("err: writing the status line out of order")
	}

	var msg string
	switch statusCode {
	case StatusOK:
		msg = "HTTP/1.1 200 OK\r\n"
	case StatusBadRequest:
		msg = "HTTP/1.1 400 Bad Request\r\n"
	case StatusServerError:
		msg = "HTTP/1.1 500 Internal Server Error\r\n"
	default:
		msg = fmt.Sprintf("HTTP/1.1 %v \r\n", statusCode)
	}
	
	_, err := w.dest.Write([]byte(msg))
	if err != nil {
		return err
	}
	
	w.state = writingHeaders
	return nil
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.state != writingHeaders {
		return errors.New("err: writing the headers out of order")
	}

	for k, v := range headers {
		header := fmt.Sprintf("%v: %v\r\n", k, v)
		_, err := w.dest.Write([]byte(header))
		if err != nil {
			return err
		}
	}

	_, err := w.dest.Write([]byte("\r\n"))
	if err != nil {
		return err
	}	
	w.state = writingBody
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.state != writingBody {
		return 0, errors.New("err: writing the body out of order")
	}

	n, err := w.dest.Write(p)
	if err != nil {
		return 0, err
	}
	w.state = writingTrailers
	return n, nil
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if (w.state != writingBody) {
		return 0, errors.New("err: writing chunked body out of order")
	}
	
	body := fmt.Sprintf("%x\r\n%s\r\n", len(p), p)

	n, err := w.dest.Write([]byte(body))
	if err != nil {
		return 0, fmt.Errorf("failed to write chunked body to destination: %v", err)
	}
	w.state = writingBody
	return n, nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if (w.state != writingBody) {
		return 0, errors.New("err: writing chunked body done out of order")
	}
	
	body := "0\r\n"

	n, err := w.dest.Write([]byte(body))
	if err != nil {
		return 0, fmt.Errorf("failed to writed end of chunked body to destination: %v", err)
	}
	w.state = writingTrailers
	return n, nil
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if (w.state != writingTrailers) {
		return errors.New("err: writing trailers out of order")
	}
	
	trailerHeader, ok := h.Get("trailer")
	if !ok {
		return errors.New("err: retrieving the trailer headers from the headers. are you sure you want to write trailers?")
	}

	keys := strings.SplitSeq(trailerHeader, ",")
	for key := range keys {
		key = strings.TrimSpace(key)
		value, ok := h.Get(key)
		if !ok {
			return errors.New("err: trailer missing that was specified in the trailer header")
		}

		trailer := fmt.Sprintf("%v: %v\r\n", key, value)
		_, err := w.dest.Write([]byte(trailer))
		if err != nil {
			return fmt.Errorf("failed writing trailer: %v", err)
		}
	}

	_, err := w.dest.Write([]byte("\r\n"))
	if err != nil {
		return fmt.Errorf("failed writing the final crlf: %v", err)
	}

	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	hdrs := headers.NewHeaders()

	hdrs["content-length"] = strconv.Itoa(contentLen)
	hdrs["connection"] = "close"
	hdrs["content-type"] = "text/plain"

	return hdrs
}
