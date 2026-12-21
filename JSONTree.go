package JSON_parser

import "fmt"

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

func (j *JSONNode) checkEmpty() error {
	if j == nil {
		return fmt.Errorf("error: the tree is empty")
	}

	return nil
}

func (j *JSONNode) checkKind(kind Kind) error {
	if j.kind != kind {
		return fmt.Errorf("error: incompatible kind")
	}

	return nil
}

func (j *JSONNode) GetChild() *JSONNode {
	if j != nil {
		return j.leftChild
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
	}

	return siblings
}

func (j *JSONNode) GetKind() (Kind, error) {
	if err := j.checkEmpty(); err != nil {
		return invalid, err
	}

	return j.kind, nil
}

func (j *JSONNode) GetKey() (string, error) {
	if err := j.checkEmpty(); err != nil {
		return "", err
	}

	return j.key, nil
}

func (j *JSONNode) GetNumber() (float64, error) {
	if err := j.checkEmpty(); err != nil {
		return 0, err
	}

	if err := j.checkKind(number); err != nil {
		return 0, err
	}

	return j.num, nil
}

func (j *JSONNode) GetString() (string, error) {
	if err := j.checkEmpty(); err != nil {
		return "", err
	}

	if err := j.checkKind(str); err != nil {
		return "", err
	}

	return j.str, nil
}

func (j *JSONNode) GetBoolean() (bool, error) {
	if err := j.checkEmpty(); err != nil {
		return false, err
	}

	if err := j.checkKind(boolean); err != nil {
		return false, err
	}

	return j.boolean, nil
}

func (j *JSONNode) GetArray() ([]any, error) {
	if err := j.checkEmpty(); err != nil {
		return nil, err
	}

	if err := j.checkKind(array); err != nil {
		return nil, err
	}

	return j.array, nil
}
