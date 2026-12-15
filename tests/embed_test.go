package tests

import "testing"

type base1 struct{}

func (b *base1) Method() string { return "hello from 1" }

type base2 struct{}

// func (b *base2) Method() string { return "hello from 2" }

type child struct {
	base1
	base2
}

type hasMethod interface {
	Method() string
}

func callMethod(h any) string {
	if hm, ok := h.(hasMethod); ok {
		return hm.Method()
	}
	panic("object does not implement hasMethod")
}

func TestStructEmbed(t *testing.T) {
	c := &child{}
	t.Log(callMethod(c))

	var err error

	_, ok := err.(hasMethod)
	t.Log("ok=", ok)
}
