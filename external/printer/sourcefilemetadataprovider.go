package printer

import (
	"github.com/machship/typescript-go/external/ast"
	"github.com/machship/typescript-go/external/tspath"
)

type SourceFileMetaDataProvider interface {
	GetSourceFileMetaData(path tspath.Path) *ast.SourceFileMetaData
}
