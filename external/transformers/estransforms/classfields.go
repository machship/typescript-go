package estransforms

import (
	"github.com/machship/typescript-go/external/ast"
	"github.com/machship/typescript-go/external/printer"
	"github.com/machship/typescript-go/external/transformers"
)

type classFieldsTransformer struct {
	transformers.Transformer
}

func (ch *classFieldsTransformer) visit(node *ast.Node) *ast.Node {
	return node // !!!
}

func newClassFieldsTransformer(emitContext *printer.EmitContext) *transformers.Transformer {
	tx := &classFieldsTransformer{}
	return tx.NewTransformer(tx.visit, emitContext)
}
