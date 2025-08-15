package fourslash_test

import (
	"testing"

	"github.com/machship/typescript-go/external/fourslash"
	. "github.com/machship/typescript-go/external/fourslash/tests/util"
	"github.com/machship/typescript-go/external/lsp/lsproto"
	"github.com/machship/typescript-go/external/testutil"
)

func TestStringCompletionDetails(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `const a: "aa" | "bb" = "/**/";`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyCompletions(t, "", &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &DefaultCommitCharacters,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{
				&lsproto.CompletionItem{
					Label:  "aa",
					Kind:   PtrTo(lsproto.CompletionItemKindConstant),
					Detail: PtrTo("aa"),
					TextEdit: &lsproto.TextEditOrInsertReplaceEdit{
						TextEdit: &lsproto.TextEdit{
							Range: lsproto.Range{
								Start: lsproto.Position{Line: 0, Character: 24},
								End:   lsproto.Position{Line: 0, Character: 24},
							},
							NewText: "aa",
						},
					},
				},
			},
		},
	})
}
