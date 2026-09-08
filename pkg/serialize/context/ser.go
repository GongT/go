package context

type SerializeContext = *serializeContext
type serializeContext struct {
}

func NewSerializeContext() SerializeContext {
	return &serializeContext{}
}
