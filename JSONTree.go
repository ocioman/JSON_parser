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
