package context

type DeserializeContext = *deserializeContext
type deserializeContext struct {
	buff   []byte
	offset int
}

func NewDeserializeContext(buff []byte) DeserializeContext {
	return &deserializeContext{
		buff:   buff,
		offset: 0,
	}
}

func (d *deserializeContext) SubBuffer(end int) DeserializeContext {
	r := &deserializeContext{
		buff:   d.buff[d.offset:end],
		offset: d.offset,
	}
	d.offset = end
	return r
}
