// Package request is responsible for the work
// with http requests
package request

import (
	"errors"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HTTPVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	requestText, err := io.ReadAll(reader)
	if err != nil {
		return &Request{}, errors.New("error reading from request")
	}

	requestLine, err := parseRequestLine(string(requestText))
	if err != nil {
		return &Request{}, errors.New("error parsing request line")
	}

	return &Request{requestLine}, nil
}

func parseRequestLine(request string) (RequestLine, error) {
	requestLineStr := strings.Split(request, "\r\n")[0]
	requestLineArr := strings.Split(requestLineStr, " ")
	if len(requestLineArr) != 3 {
		return RequestLine{}, errors.New("failed parsing request line")
	}

	httpVersion := strings.Split(requestLineArr[2], "/")[1]
	if httpVersion != "1.1" {
		return RequestLine{}, errors.New("http version not supported")
	}

	requestTarget := requestLineArr[1]

	method := requestLineArr[0]
	if strings.ToUpper(method) != method {
		return RequestLine{}, errors.New("method must contain only uppercase letters")
	}

	return RequestLine{
		HTTPVersion:   httpVersion,
		RequestTarget: requestTarget,
		Method:        method,
	}, nil
}
