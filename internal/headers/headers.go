// Package headers is responsible for parsing request headers
// and sending responses
package headers

import (
	"errors"
	"slices"
	"strings"
	"unicode"
)

const crlf = "\r\n"
const separator = ":"

var keySpecialChars = []rune{'!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~'}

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

	trimmedKey := strings.Trim(keyText, " ")
	if !isKeyValid(trimmedKey) {
		return 0, false, errors.New("key name contains invalid characters")
	}

	key := strings.ToLower(trimmedKey)
	value := strings.Trim(valueText, " ")
	numBytesConsumed := fieldLineEnd + 2

	// check if key already exists
	prev, ok := h[key]
	if ok {
		value = prev + "," + value
	}

	h[key] = value
	return numBytesConsumed, false, nil
}

func (h Headers) Get(key string) (string, bool) {
	parsedKey := strings.ToLower(strings.Trim(key, " "))

	val, ok := h[parsedKey]
	return val, ok
}


func isKeyValid(trimmedKey string) bool {
	for i := 0; i < len(trimmedKey); i++ {
		c := rune(trimmedKey[i])

		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && !slices.Contains(keySpecialChars, c) {
			return false
		}
	}

	return true
}
