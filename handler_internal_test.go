package htmlform

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"unger.software/go-fs"
	"unger.software/go-fs/multipartfs"
)

// moduleType is declared in the module github.com/domonda/go-htmlform
// and stands in for a type of the old go-fs module path,
// which this module doesn't depend on.
type moduleType string

func TestTypeFromModule(t *testing.T) {
	const modulePath = "github.com/domonda/go-htmlform"
	typeOfModuleType := reflect.TypeFor[moduleType]()

	type withField struct{ F moduleType }
	for name, argType := range map[string]reflect.Type{
		"type":                 typeOfModuleType,
		"pointer":              reflect.TypeFor[*moduleType](),
		"slice":                reflect.TypeFor[[]moduleType](),
		"array":                reflect.TypeFor[[2]moduleType](),
		"map key":              reflect.TypeFor[map[moduleType]int](),
		"map value":            reflect.TypeFor[map[string]moduleType](),
		"unnamed struct field": reflect.TypeFor[struct{ F []*moduleType }](),
	} {
		assert.Equal(t, typeOfModuleType, typeFromModule(argType, modulePath), name)
	}

	// Named types declared in the module are found themselves,
	// also as unexported embedded field, which JSON sets like exported fields
	assert.Equal(t, reflect.TypeFor[withField](), typeFromModule(reflect.TypeFor[withField](), modulePath))
	assert.Equal(t, reflect.TypeFor[withField](), typeFromModule(reflect.TypeFor[struct{ withField }](), modulePath))

	for name, argType := range map[string]reflect.Type{
		"string":                 reflect.TypeFor[string](),
		"unexported field":       reflect.TypeFor[struct{ f moduleType }](),
		"recursive type":         reflect.TypeFor[recursiveSlice](),
		"other module":           reflect.TypeFor[fs.File](),
		"slice of other module":  reflect.TypeFor[[]fs.FileReader](),
		"struct of other module": reflect.TypeFor[struct{ F fs.File }](),
	} {
		assert.Nil(t, typeFromModule(argType, "github.com/other/module"), name)
	}

	// A module path is matched as whole path element, not as string prefix
	assert.Nil(t, typeFromModule(typeOfModuleType, "github.com/domonda/go-html"))
}

// recursiveSlice must not make typeFromModule loop forever.
type recursiveSlice []recursiveSlice

func TestTypeFromModule_goFS(t *testing.T) {
	// Packages of the go-fs module are found by its module path
	assert.Equal(t, reflect.TypeFor[fs.File](), typeFromModule(reflect.TypeFor[[]fs.File](), goFSModulePath))
	assert.Equal(t, reflect.TypeFor[multipartfs.MultipartFileSystem](), typeFromModule(reflect.TypeFor[*multipartfs.MultipartFileSystem](), goFSModulePath))

	// The current go-fs types are not types of the old module path
	assert.Nil(t, typeFromModule(reflect.TypeFor[fs.File](), oldGoFSModulePath))
	assert.Nil(t, typeFromModule(reflect.TypeFor[fs.FileReader](), oldGoFSModulePath))
}
