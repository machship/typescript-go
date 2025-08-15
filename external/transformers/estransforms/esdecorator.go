package estransforms

import (
	"github.com/microsoft/typescript-go/external/ast"
	"github.com/microsoft/typescript-go/external/printer"
	"github.com/microsoft/typescript-go/external/transformers"
)

type esDecoratorTransformer struct {
	transformers.Transformer
}

func (ch *esDecoratorTransformer) visit(node *ast.Node) *ast.Node {
	return node // !!!
}

func newESDecoratorTransformer(emitContext *printer.EmitContext) *transformers.Transformer {
	tx := &esDecoratorTransformer{}
	return tx.NewTransformer(tx.visit, emitContext)
}
