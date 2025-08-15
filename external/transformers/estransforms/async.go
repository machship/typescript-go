package estransforms

import (
	"github.com/machship/typescript-go/external/ast"
	"github.com/machship/typescript-go/external/printer"
	"github.com/machship/typescript-go/external/transformers"
)

type asyncTransformer struct {
	transformers.Transformer
}

func (ch *asyncTransformer) visit(node *ast.Node) *ast.Node {
	return node // !!!
}

func newAsyncTransformer(emitContext *printer.EmitContext) *transformers.Transformer {
	tx := &asyncTransformer{}
	return tx.NewTransformer(tx.visit, emitContext)
}
