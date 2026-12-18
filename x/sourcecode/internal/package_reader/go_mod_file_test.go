package package_reader

import (
	"testing"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
)

func TestGoModFile(t *testing.T) {
	defer mytest.StartTesting(t)()

	me, _ := myenv.CurrentFileLine()

	mod, err := FindGoMod(me)
	mytest.NoError(t, err)

	modName, err := mod.GetModuleName()
	mytest.NoError(t, err)
	assert.Equal(t, "github.com/gongt/go", modName)

	meLoc, err := mod.CalculateImportPath(me)
	mytest.NoError(t, err)
	assert.Equal(t, "github.com/gongt/go/x/sourcecode/internal/package_reader", meLoc)
}
