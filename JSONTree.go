package JSON_parser

import (
	"fmt"
	"io"
	"strings"
)

type Kind uint8

const (
	invalid Kind = iota
	number
	boolean
	str
	object
	array
)

type JSONNode struct {
	kind         Kind
	key          string
	str          string
	num          float64
	boolean      bool
	array        []any
	leftChild    *JSONNode
	rightSibling *JSONNode
}

type emptyErr struct {
}

func (e emptyErr) Error() string {
	return "error: the tree is empty"
}

type incompatibleKindErr struct {
}

func (e incompatibleKindErr) Error() string {
	return "error: incompatible kind"
}

func NewJSONNode[T any](content T, key string) (*JSONNode, error) {
	node := &JSONNode{key: key}

	switch v := any(content).(type) {
	case float64:
		node.num = v
		node.kind = number
	case bool:
		node.boolean = v
		node.kind = boolean
	case []any:
		node.array = v
		node.kind = array
	case string:
		node.str = v
		node.kind = str
	default:
		return nil, incompatibleKindErr{}
	}

	return node, nil
}

func (j *JSONNode) SetLeftChild(node *JSONNode) error {
	if j == nil {
		return emptyErr{}
	}

	j.leftChild = node

	return nil
}

func (j *JSONNode) SetRightSibling(node *JSONNode) error {
	if j == nil {
		return emptyErr{}
	}

	j.rightSibling = node

	return nil
}

func (j *JSONNode) GetChild() *JSONNode {
	if j != nil {
		return j.leftChild
	}

	return nil
}

func (j *JSONNode) GetRightSibling() *JSONNode {
	if j != nil {
		return j.rightSibling
	}

	return nil
}

func (j *JSONNode) GetSiblings() []*JSONNode {
	if j == nil {
		return nil
	}

	it := j.rightSibling

	var siblings []*JSONNode

	for it != nil {
		siblings = append(siblings, it)
		it = it.rightSibling
	}

	return siblings
}

func (j *JSONNode) GetKind() (Kind, error) {
	if j == nil {
		return invalid, emptyErr{}
	}

	return j.kind, nil
}

func (j *JSONNode) GetKey() (string, error) {
	if j == nil {
		return "", emptyErr{}
	}

	return j.key, nil
}

func (j *JSONNode) GetContent[T any]() (T, error) {
	var zero T
	if j == nil {
		return zero, emptyErr{}
	}

	var content any
	switch j.kind {
	case number:
		content = j.num
	case boolean:
		content = j.boolean
	case array:
		content = j.array
	case str:
		content = j.str
	default:
		return zero, incompatibleKindErr{}
	}

	value, ok := content.(T)
	if !ok {
		return zero, incompatibleKindErr{}
	}
	return value, nil
}

func (j *JSONNode) PrintPreorder(w io.Writer) error {
	if j == nil {
		return emptyErr{}
	}

	return printNodePreorder(w, j, 0)
}

func printNodePreorder(w io.Writer, node *JSONNode, depth int) error {
	for current := node; current != nil; current = current.rightSibling {
		indent := strings.Repeat("  ", depth)
		if current.key != "" {
			if _, err := fmt.Fprintf(w, "%s%s: ", indent, current.key); err != nil {
				return err
			}
		} else if _, err := fmt.Fprint(w, indent); err != nil {
			return err
		}

		switch current.kind {
		case object:
			if _, err := fmt.Fprintln(w, "object"); err != nil {
				return err
			}
			if err := printNodePreorder(w, current.leftChild, depth+1); err != nil {
				return err
			}
		case array:
			if _, err := fmt.Fprintln(w, "array"); err != nil {
				return err
			}
			if err := printArrayPreorder(w, current.array, depth+1); err != nil {
				return err
			}
		case number:
			if _, err := fmt.Fprintln(w, current.num); err != nil {
				return err
			}
		case boolean:
			if _, err := fmt.Fprintln(w, current.boolean); err != nil {
				return err
			}
		case str:
			if _, err := fmt.Fprintln(w, current.str); err != nil {
				return err
			}
		default:
			return incompatibleKindErr{}
		}
	}

	return nil
}

func printArrayPreorder(w io.Writer, values []any, depth int) error {
	indent := strings.Repeat("  ", depth)
	for _, value := range values {
		switch item := value.(type) {
		case *JSONNode:
			if err := printNodePreorder(w, item, depth); err != nil {
				return err
			}
		case []any:
			if _, err := fmt.Fprintf(w, "%sarray\n", indent); err != nil {
				return err
			}
			if err := printArrayPreorder(w, item, depth+1); err != nil {
				return err
			}
		case string:
			if _, err := fmt.Fprintf(w, "%s- %s\n", indent, item); err != nil {
				return err
			}
		case float64, bool:
			if _, err := fmt.Fprintf(w, "%s- %v\n", indent, item); err != nil {
				return err
			}
		default:
			return incompatibleKindErr{}
		}
	}

	return nil
}
