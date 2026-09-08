package compose

type privateInt int64

func (p privateInt) Foo() privateInt {
	return p * 2
}

type PublicInt privateInt

func (p PublicInt) Bar() PublicInt {
	return p * 3
}

type TypeWithRef struct {
	field1 privateInt
	field2 PublicInt
}
