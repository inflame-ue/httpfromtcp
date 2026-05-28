package request

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/inflame-ue/httpfromtcp/internal/headers"
)

var isCapitalLetters = regexp.MustCompile(`^[A-Z]+$`).MatchString

const bufferSize = 8
const clrf = "\r\n"

type parserState int

const (
	requestStateInitialized parserState = iota
	requestStateDone
	requestStateParsingHeaders
	requestStateParsingBody
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	State       parserState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.State != requestStateDone {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return totalBytesParsed, nil
		}

		totalBytesParsed += n
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.State {
	case requestStateInitialized:
		requestLine, n, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}
		r.State = requestStateParsingHeaders
		r.RequestLine = *requestLine
		return n, nil
	case requestStateParsingHeaders:
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if done {
			r.State = requestStateParsingBody
		}
		return n, nil
	case requestStateParsingBody:
		contentLength, ok := r.Headers.Get("content-length")
		if !ok {
			r.State = requestStateDone
			return 0, nil
		}
		
		contentLengthInt, err := strconv.Atoi(contentLength)
		if err != nil {
			return 0, err
		}

		r.Body = append(r.Body, data...)
		if len(r.Body) > contentLengthInt {
			return 0, errors.New("err: request body length is mismatched from the length specified in content-length")
		}
		if len(r.Body) == contentLengthInt {
			r.State = requestStateDone
		}
		return len(data), nil
	case requestStateDone:
		return 0, errors.New("err: cannot read data in a done state")
	default:
		return 0, errors.New("err: unknown state")
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := Request{
		State:   requestStateInitialized,
		Headers: headers.NewHeaders(),
	}
	buffer := make([]byte, bufferSize)
	readToIndex := 0

	for request.State != requestStateDone {
		if readToIndex == len(buffer) {
			newBuffer := make([]byte, len(buffer)*2)
			copy(newBuffer, buffer)
			buffer = newBuffer
		}

		read, err := reader.Read(buffer[readToIndex:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				if request.State == requestStateParsingHeaders {
					return &Request{}, errors.New("err: missing clrf at the end of headers")
				}
				if request.State == requestStateParsingBody {
					return &Request{}, errors.New("err: reached eof, but still parsing body")
				}
				request.State = requestStateDone
				break
			}
			return &Request{}, fmt.Errorf("err: failed to read into buffer: %v", err)
		}
		readToIndex += read

		parsed, err := request.parse(buffer[:readToIndex])
		if err != nil {
			return &Request{}, err
		}

		newBuffer := make([]byte, len(buffer))
		copy(newBuffer, buffer[parsed:])
		buffer = newBuffer
		readToIndex -= parsed
	}

	return &request, nil
}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	requestParts := strings.Split(string(data), clrf)
	if len(requestParts) < 2 {
		return &RequestLine{}, 0, nil
	}

	requestLineParts := strings.Split(requestParts[0], " ")

	if len(requestLineParts) != 3 {
		return &RequestLine{}, 0, errors.New("err: the request line must contain exactly three parts")
	}

	if len(strings.Split(requestLineParts[2], "/")) != 2 {
		return &RequestLine{}, 0, errors.New("err: the version must be in the format HTTP/1.1")
	}

	method, target, version := requestLineParts[0], requestLineParts[1], strings.Split(requestLineParts[2], "/")[1]

	if !isCapitalLetters(method) {
		return &RequestLine{}, 0, fmt.Errorf("err: method %v should contain capital letters only", method)
	}

	if version != "1.1" {
		return &RequestLine{}, 0, errors.New("err: HTTP versions other than 1.1 are not supported")
	}

	requestLine := RequestLine{
		HttpVersion:   version,
		RequestTarget: target,
		Method:        method,
	}

	return &requestLine, len(requestParts[0]) + len(clrf), nil
}
