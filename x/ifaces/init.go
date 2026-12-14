package ifaces

type Initializer interface {
	Initialize()
}

type Validator interface {
	Validate() error
}
