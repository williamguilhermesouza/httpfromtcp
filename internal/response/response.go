// Package response formats responses
package response

import (
	"errors"
	"fmt"
	"io"

	"github.com/williamguilhermesouza/httpfromtcp/internal/headers"
)

type StatusCode int

type Writer struct {
	Writer      io.Writer
	WriterState int
}

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

const (
	writerStateWriteStatusLine int = 0
	writerStateWriteHeaders    int = 1
	writerStateWriteBody       int = 2
	writerStateDone            int = 3
	writerStateWriteTrailers   int = 4
)

var StatusReasonByCode = map[StatusCode]string{
	200: "OK",
	400: "Bad Request",
	500: "Internal Server Error",
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.WriterState != writerStateWriteStatusLine {
		return errors.New("expected writer in the initial state")
	}

	statusLine := fmt.Sprintf(
		"HTTP/1.1 %v %v\r\n",
		statusCode,
		StatusReasonByCode[statusCode])

	_, err := w.Writer.Write([]byte(statusLine))

	w.WriterState = writerStateWriteHeaders
	return err
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()

	h["content-length"] = fmt.Sprintf("%d", contentLen)
	h["connection"] = "close"
	h["content-type"] = "text/plain"

	return h
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.WriterState != writerStateWriteHeaders {
		return errors.New("expected state to write body")
	}

	for key, value := range headers {
		item := fmt.Sprintf("%v: %v\r\n", key, value)
		_, err := w.Writer.Write([]byte(item))
		if err != nil {
			return err
		}
	}

	_, err := w.Writer.Write([]byte("\r\n"))

	w.WriterState = writerStateWriteBody
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.WriterState != writerStateWriteBody {
		return 0, errors.New("expected state to write body")
	}

	wroteBytes, err := w.Writer.Write(p)
	w.WriterState = writerStateWriteTrailers
	return wroteBytes, err
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.WriterState != writerStateWriteBody {
		return 0, errors.New("expected state to write body")
	}

	total := 0

	// chunk size in HEX + CRLF
	n, err := fmt.Fprintf(w.Writer, "%x\r\n", len(p))
	if err != nil {
		return total, err
	}
	total += n

	// chunk data
	n, err = w.Writer.Write(p)
	if err != nil {
		return total, err
	}
	total += n

	// CRLF after data
	n, err = w.Writer.Write([]byte("\r\n"))
	if err != nil {
		return total, err
	}
	total += n

	return total, nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.WriterState != writerStateWriteBody {
		return 0, errors.New("invalid state")
	}

	n, err := w.Writer.Write([]byte("0\r\n"))
	if err != nil {
		return 0, err
	}

	w.WriterState = writerStateWriteTrailers
	return n, nil
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if w.WriterState != writerStateWriteTrailers {
		return errors.New("expected state to write trailers")
	}

	for k, v := range h {
		if _, err := fmt.Fprintf(w.Writer, "%s: %s\r\n", k, v); err != nil {
			return err
		}
	}

	// final CRLF (ends trailers)
	_, err := w.Writer.Write([]byte("\r\n"))
	w.WriterState = writerStateDone
	return err
}
