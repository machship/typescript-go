package estransforms

import (
	"github.com/machship/typescript-go/external/ast"
	"github.com/machship/typescript-go/external/printer"
	"github.com/machship/typescript-go/external/transformers"
)

type classStaticBlockTransformer struct {
	transformers.Transformer
}

func (ch *classStaticBlockTransformer) visit(node *ast.Node) *ast.Node {
	return node // !!!
}

func newClassStaticBlockTransformer(emitContext *printer.EmitContext) *transformers.Transformer {
	tx := &classStaticBlockTransformer{}
	return tx.NewTransformer(tx.visit, emitContext)
}
