// Package request is responsible for the work
// with http requests
package request

import (
	"errors"
	"io"
	"strings"
)

const bufferSize = 8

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
	request := &Request{}
	readToIndex := 0
	buffer := make([]byte, bufferSize)

	for request.state != 1 {
		// grow buffer size
		if len(buffer) == readToIndex {
			newBuffer := make([]byte, len(buffer)*2)
			copy(newBuffer, buffer)
			buffer = newBuffer
		}

		numBytesRead, err := reader.Read(buffer[readToIndex:])

		readToIndex += numBytesRead
		numBytesConsumed, parseErr := request.parse(buffer[:readToIndex])
		if parseErr != nil {
			return nil, parseErr
		}

		if numBytesConsumed > 0 {
			copy(buffer, buffer[numBytesConsumed:readToIndex])
			readToIndex -= numBytesConsumed
		}

		if err == io.EOF {
			request.state = 1
			break
		} else if err != nil {
			return nil, err
		}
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
		r.state = 1
	}

	return numBytesConsumed, nil
}

func parseRequestLine(request *Request, data string) (int, error) {
	requestLineStr, _, ok := strings.Cut(data, "\r\n")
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

	return len(requestLineStr) + 2, nil
}
