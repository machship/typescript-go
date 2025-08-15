package printer

import (
	"github.com/microsoft/typescript-go/external/ast"
	"github.com/microsoft/typescript-go/external/tspath"
)

type SourceFileMetaDataProvider interface {
	GetSourceFileMetaData(path tspath.Path) *ast.SourceFileMetaData
}
