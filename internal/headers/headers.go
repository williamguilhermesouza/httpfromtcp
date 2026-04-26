// package headers is responsible for parsing request headers
// and sending responses
package headers

import (
	"errors"
	"strings"
)

const crlf = "\r\n"
const separator = ":"

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	input := string(data)
	fieldLineEnd := strings.Index(input, crlf)
	if fieldLineEnd == -1 {
		return 0, false, nil
	}

	// end reached
	if fieldLineEnd == 0 {
		return 2, true, nil
	}

	fieldLineText := input[:fieldLineEnd]
	keyText, valueText, ok := strings.Cut(fieldLineText, separator)
	if !ok {
		return 0, false, errors.New("colon separator not found")
	}

	if keyText[len(keyText)-1] == ' ' {
		return 0, false, errors.New("whitespace between key name and separator")
	}


	key := strings.Trim(keyText, " ")
	value := strings.Trim(valueText, " ")
	numBytesConsumed := fieldLineEnd + 2
	
	h[key] = value
	return numBytesConsumed, false, nil
}
