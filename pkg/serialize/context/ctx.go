package context

type Serializer interface {
	Serialize(ctx SerializeContext) error
}

type Deserializer interface {
	Deserialize(ctx DeserializeContext) error
}

type Serializable interface {
	Serializer
	Deserializer
}
