package compose

import "github.com/gongt/go/pkg/serialize/context"

var _ context.Serializable = (*TypeWithSerialize)(nil)

type TypeWithSerialize struct{}

func (t *TypeWithSerialize) Serialize() ([]byte, error) {
	return nil, nil
}
