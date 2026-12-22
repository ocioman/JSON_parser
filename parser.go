package JSON_parser

import (
	"bufio"
	"fmt"
	"strconv"
)

func skipJSONWhitespace(r *bufio.Reader) error {
	for {
		b, err := r.ReadByte()
		if err != nil {
			return err
		}

		switch b {
		case ' ', '\t', '\n', '\r':
			continue
		default:
			return r.UnreadByte()
		}
	}
}

func checkChar(wanted rune, obtained byte) error {
	if rune(obtained) != wanted {
		return fmt.Errorf("error: wanted '%c', got '%c' instead", wanted, rune(obtained))
	}

	return nil
}

func readKey(r *bufio.Reader) (string, error) {
	next, err := r.ReadByte()
	var prev byte

	if err != nil {
		return "", err
	}

	err = checkChar('"', next)

	if err != nil {
		return "", err
	}

	if c, err := r.Peek(1); err == nil {
		if c[0] == '"' {
			return "", fmt.Errorf("error: key is empty")
		}
	} else {
		return "", err
	}

	var key []rune

	next = ' '

	for {
		if next == '"' {
			if prev == '\\' {
				key = key[0 : len(key)-1]
				key = append(key, '"')
			} else {
				break
			}
		} else {
			key = append(key, rune(next))
		}

		prev = next

		next, err = r.ReadByte()

		if err != nil {
			return "", err
		}
	}

	key = key[1:]

	return string(key), nil
}

func checkKind(r *bufio.Reader) (Kind, error) {

	next, err := r.Peek(1)

	if err != nil {
		return invalid, err
	}

	switch next[0] {
	case '"':
		return str, err
	case '[':
		return array, err
	case 't':
		return boolean, err
	case 'f':
		return boolean, err
	case '{':
		return object, err
	default:
		if next[0] >= '0' && next[0] <= '9' {
			return number, err
		}

		return invalid, incompatibleKindErr{}
	}
}

func parseNumber(r *bufio.Reader) (float64, error) {
	var next byte
	var err error
	var numStr []rune

	for {
		if c, err := r.Peek(1); err == nil {
			if c[0] == ',' || c[0] == '}' || c[0] == '\n' || c[0] == '\r' || c[0] == '\t' || c[0] == ' ' {
				break
			}
		} else {
			return 0, err
		}

		next, err = r.ReadByte()

		if err != nil {
			return 0, err
		}

		numStr = append(numStr, rune(next))
	}

	num, err := strconv.ParseFloat(string(numStr), 64)

	if err != nil {
		return 0, err
	}

	return num, err
}

func parseString(r *bufio.Reader) (string, error) {
	var str []rune
	var prev byte

	next, err := r.ReadByte()

	if err != nil {
		return "", err
	}

	err = checkChar('"', next)

	if err != nil {
		return "", err
	}

	next, err = r.ReadByte()

	if err != nil {
		return "", err
	}

	for {
		if next == '"' {
			if prev == '\\' {
				str = str[0 : len(str)-1]
				str = append(str, '"')
			} else {
				break
			}
		} else {
			str = append(str, rune(next))
		}

		prev = next

		next, err = r.ReadByte()

		if err != nil {
			return "", err
		}
	}

	return string(str), err
}

func parseBool(r *bufio.Reader) (bool, error) {
	var boolStr []rune
	var err error
	var next byte

	for {
		if c, err := r.Peek(1); err == nil {
			if c[0] == ',' || c[0] == '}' || c[0] == '\n' || c[0] == '\r' || c[0] == '\t' || c[0] == ' ' {
				break
			}
		} else {
			return false, err
		}

		next, err = r.ReadByte()

		if err != nil {
			return false, err
		}

		boolStr = append(boolStr, rune(next))
	}

	if string(boolStr) == "true" {
		return true, err
	} else if string(boolStr) == "false" {
		return false, err
	}

	return false, incompatibleKindErr{}
}

func ParseObject(root *JSONNode, r *bufio.Reader) error {
	err := skipJSONWhitespace(r)

	if err != nil {
		return err
	}

	opening, err := r.ReadByte()

	if err != nil {
		return err
	}

	err = checkChar('{', opening)

	if err != nil {
		return err
	}

	err = skipJSONWhitespace(r)

	if err != nil {
		return err
	}

	if c, err := r.Peek(1); err == nil {
		err = checkChar('"', c[0])

		if err != nil {
			return err
		}
	} else {
		return err
	}

	for {
		key, err := readKey(r)

		if err != nil {
			return err
		}

		root.key = key

		err = skipJSONWhitespace(r)

		if err != nil {
			return err
		}

		colon, err := r.ReadByte()

		if err != nil {
			return err
		}

		err = checkChar(':', colon)

		if err != nil {
			return err
		}

		err = skipJSONWhitespace(r)

		if err != nil {
			return err
		}

		kind, err := checkKind(r)

		if err != nil {
			return err
		}

		root.kind = kind

		switch kind {
		case object:
			root.leftChild = &JSONNode{}
			err := ParseObject(root.leftChild, r)
			if err != nil {
				return err
			}
		case number:
			num, err := parseNumber(r)

			if err != nil {
				return err
			}
			root.num = num
		case str:
			str, err := parseString(r)

			if err != nil {
				return err
			}

			root.str = str
		case boolean:
			boolean, err := parseBool(r)

			if err != nil {
				return err
			}

			root.boolean = boolean
		}

		err = skipJSONWhitespace(r)

		if err != nil {
			return err
		}

		root.rightSibling = &JSONNode{}

		if next, err := r.Peek(1); err == nil {
			if next[0] == '}' {
				_, err := r.ReadByte()

				if err != nil {
					return err
				}
				break
			} else {
				err = checkChar(',', next[0])

				if err != nil {
					return err
				}

				_, err := r.ReadByte()

				if err != nil {
					return err
				}
			}
		} else {
			return err
		}

		root = root.rightSibling

		err = skipJSONWhitespace(r)

		if err != nil {
			return err
		}
	}

	root.rightSibling = nil

	return nil
}
