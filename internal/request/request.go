// Package request is responsible for the work
// with http requests
package request

import (
	"errors"
	"io"
	"strings"
)

const bufferSize = 8
const crlf = "\r\n"

const requestStateInitialized = 0
const requestStateDone = 1

type Request struct {
	RequestLine RequestLine
	state       int
}

type RequestLine struct {
	HTTPVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := &Request{state: requestStateInitialized}
	readToIndex := 0
	buffer := make([]byte, bufferSize)

	for request.state != requestStateDone {
		// grow buffer size
		if len(buffer) == readToIndex {
			newBuffer := make([]byte, len(buffer)*2)
			copy(newBuffer, buffer)
			buffer = newBuffer
		}

		// read into buffer
		numBytesRead, err := reader.Read(buffer[readToIndex:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				request.state = requestStateDone
				break
			}

			return nil, err
		}
		readToIndex += numBytesRead

		// parse from the buffer
		numBytesConsumed, err := request.parse(buffer[:readToIndex])
		if err != nil {
			return nil, err
		}

		copy(buffer, buffer[numBytesConsumed:readToIndex])
		readToIndex -= numBytesConsumed
	}

	return request, nil
}

func (r *Request) parse(data []byte) (int, error) {
	if r.state == 1 {
		return 0, errors.New("trying to read data in done state")
	} else if r.state != 0 {
		return 0, errors.New("unknown data state")
	}

	numBytesConsumed, err := parseRequestLine(r, string(data))
	if err != nil {
		return 0, err
	}

	if numBytesConsumed > 0 {
		r.state = requestStateDone
	}

	return numBytesConsumed, nil
}

func parseRequestLine(request *Request, data string) (int, error) {
	requestLineStr, _, ok := strings.Cut(data, crlf)
	if !ok {
		return 0, nil
	}

	requestLineArr := strings.Split(requestLineStr, " ")
	if len(requestLineArr) != 3 {
		return 0, errors.New("failed parsing request line")
	}

	versionParts := strings.Split(requestLineArr[2], "/")
	if len(versionParts) != 2 {
		return 0, errors.New("invalid http version text")
	}
	httpVersion := versionParts[1]
	if httpVersion != "1.1" {
		return 0, errors.New("http version not supported")
	}

	requestTarget := requestLineArr[1]

	method := requestLineArr[0]
	if strings.ToUpper(method) != method {
		return 0, errors.New("method must contain only uppercase letters")
	}

	requestLine := RequestLine{
		HTTPVersion:   httpVersion,
		RequestTarget: requestTarget,
		Method:        method,
	}

	request.RequestLine = requestLine

	return len(requestLineStr) + len(crlf), nil
}
