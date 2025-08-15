package ls

import (
	"github.com/microsoft/typescript-go/external/compiler"
	"github.com/microsoft/typescript-go/external/lsp/lsproto"
)

type Host interface {
	GetProgram() *compiler.Program
	GetPositionEncoding() lsproto.PositionEncodingKind
	GetLineMap(fileName string) *LineMap
}
