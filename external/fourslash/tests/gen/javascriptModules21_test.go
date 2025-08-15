package fourslash_test

import (
	"testing"

	"github.com/microsoft/typescript-go/external/fourslash"
	. "github.com/microsoft/typescript-go/external/fourslash/tests/util"
	"github.com/microsoft/typescript-go/external/ls"
	"github.com/microsoft/typescript-go/external/lsp/lsproto"
	"github.com/microsoft/typescript-go/external/testutil"
)

func TestJavascriptModules21(t *testing.T) {
	t.Parallel()
	t.Skip()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `// @allowJs: true
// @module: system
// @Filename: mod.js
function foo() { return {a: true}; }
module.exports = foo();
// @Filename: app.js
import mod from "./mod"
mod./**/`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyCompletions(t, "", &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &DefaultCommitCharacters,
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Exact: []fourslash.CompletionsExpectedItem{
				&lsproto.CompletionItem{
					Label: "a",
					Kind:  PtrTo(lsproto.CompletionItemKindField),
				},
				&lsproto.CompletionItem{
					Label:    "mod",
					Kind:     PtrTo(lsproto.CompletionItemKindText),
					SortText: PtrTo(string(ls.SortTextJavascriptIdentifiers)),
				},
			},
		},
	})
}
