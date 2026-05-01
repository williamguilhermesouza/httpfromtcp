// Package request is responsible for the work
// with http requests
package request

import (
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/williamguilhermesouza/httpfromtcp/internal/headers"
)

const bufferSize = 8
const crlf = "\r\n"

const requestStateInitialized = 0
const requestStateDone = 1
const requestStateParsingHeaders = 2
const requestStateParsingBody = 3

type Request struct {
	RequestLine 	RequestLine
	Headers     	headers.Headers
	ContentLength	int
	Body        	[]byte
	state       	int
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
				if request.state != requestStateDone {
					return nil, errors.New("malformed request: incomplete http request")
				}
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
	if r.state == requestStateDone {
		return 0, errors.New("trying to read data in done state")
	}

	totalBytesParsed := 0
	for r.state != requestStateDone {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}

		if n <= 0 {
			return totalBytesParsed, nil
		}

		totalBytesParsed += n
	}

	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.state {
	case requestStateInitialized:
		numBytesConsumed, err := parseRequestLine(r, string(data))
		if err != nil {
			return 0, err
		}

		if numBytesConsumed > 0 {
			r.state = requestStateParsingHeaders
		}

		return numBytesConsumed, nil
	case requestStateDone:
		return 0, errors.New("trying to read data in done state")
	case requestStateParsingHeaders:
		if r.Headers == nil {
			r.Headers = headers.NewHeaders()
		}

		totalBytesConsumed := 0

		for {
			bytesConsumed, done, err := r.Headers.Parse(data[totalBytesConsumed:])
			if err != nil {
				return 0, err
			}

			// need more data
			if bytesConsumed == 0 {
				return totalBytesConsumed, nil
			}

			totalBytesConsumed += bytesConsumed

			if done {
				if contentLength, ok := r.Headers.Get("content-length"); ok {
					l, err := strconv.Atoi(contentLength)
					if err != nil {
						return 0, err
					}

					if l < 0 {
						return 0, errors.New("content-length must not be negative")
					} else if l == 0 {
						r.state = requestStateDone
						return totalBytesConsumed, nil
					}

					r.ContentLength = l
					r.state = requestStateParsingBody
				} else {
					r.state = requestStateDone
				}
				break
			}
		}

		return totalBytesConsumed, nil
	case requestStateParsingBody:
		contentLength := r.ContentLength
		prevBodyLen := len(r.Body)
		dataLen := len(data)

		remaining := contentLength - prevBodyLen
		if remaining <= 0 {
			r.state = requestStateDone
			return 0, nil
		}

		toRead := min(dataLen, remaining)

		r.Body = append(r.Body, data[:toRead]...)
		bodyLen := len(r.Body)

		// need more data
		if bodyLen < contentLength {
			return toRead, nil
		} else if bodyLen > contentLength {
			return 0, errors.New("body bigger than reported content length")
		}

		r.state = requestStateDone
		return toRead, nil
	default:
		return 0, errors.New("unknown data state")
	}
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
