package fourslash_test

import (
	"testing"

	"github.com/microsoft/typescript-go/external/fourslash"
	. "github.com/microsoft/typescript-go/external/fourslash/tests/util"
	"github.com/microsoft/typescript-go/external/ls"
	"github.com/microsoft/typescript-go/external/lsp/lsproto"
	"github.com/microsoft/typescript-go/external/testutil"
)

func TestCompletionSatisfiesKeyword(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `const x = { a: 1 } /*1*/
function foo() {
    const x = { a: 1 } /*2*/
}`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyCompletions(t, []string{"1", "2"}, &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &DefaultCommitCharacters,
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{
				&lsproto.CompletionItem{
					Label:    "satisfies",
					SortText: PtrTo(string(ls.SortTextGlobalsOrKeywords)),
				},
			},
		},
	})
}
