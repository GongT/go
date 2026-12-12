package pkg2

type PointerToType2 = *PublicType2
type PublicType2 struct {
	Field1       internal.InternalType2
	Field2       func(ch <-chan int) error
	privateField uint64
}
