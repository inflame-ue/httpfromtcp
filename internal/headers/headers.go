package headers

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

var crlf = []byte("\r\n")

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func validHeaderChar(r rune) bool {
	return strings.ContainsRune("!#$%&'*+-.^_`|~", r) || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	crlfIndex := bytes.Index(data, crlf)

	if crlfIndex == -1 {
		return 0, false, nil
	}
	if crlfIndex == 0 {
		return len(crlf), true, nil
	}

	key, value, found := bytes.Cut(data[:crlfIndex], []byte(":"))
	if !found {
		return 0, false, errors.New("err: colon separator missing from the header")
	}
	if bytes.Contains(key, []byte(" ")) {
		return 0, false, errors.New("err: key cannot contains whitespace before/after")
	}

	key = bytes.ToLower(key)
	if len(key) == 0 || bytes.ContainsFunc(key, func(r rune) bool { return !validHeaderChar(r) }) {
		return 0, false, errors.New("err: invalid key format")
	}
	value = bytes.TrimSpace(value)

	if val, ok := h[string(key)]; ok {
		h[string(key)] = fmt.Sprintf("%v, %s", val, value)
	} else {
		h[string(key)] = string(value)
	}

	return crlfIndex + len(crlf), false, nil
}

func (h Headers) Get(key string) (string, bool) {
	val, ok := h[strings.ToLower(key)]
	return val, ok
}

func (h Headers) Set(key string, value string) {
	h[strings.ToLower(key)] = value
}