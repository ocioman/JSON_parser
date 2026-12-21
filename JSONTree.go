package JSON_parser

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
	if j == nil {
		var zero T
		return zero, emptyErr{}
	}

	var t T

	switch _ := any(t).(type) {
	case float64:
		if j.kind != number {
			return t, incompatibleKindErr{}
		}

		t = any(j.num)
	case bool:
		if j.kind != boolean {
			return t, incompatibleKindErr{}
		}

		t = any(j.boolean)
	case []any:
		if j.kind != array {
			return t, incompatibleKindErr{}
		}

		t = any(j.array)
	case string:
		if j.kind != str {
			return t, incompatibleKindErr{}
		}

		t = any(j.str)
	default:
		return t, incompatibleKindErr{}
	}

	return t, nil
}
