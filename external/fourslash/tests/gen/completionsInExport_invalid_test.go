package fourslash_test

import (
	"testing"

	"github.com/microsoft/typescript-go/external/fourslash"
	. "github.com/microsoft/typescript-go/external/fourslash/tests/util"
	"github.com/microsoft/typescript-go/external/ls"
	"github.com/microsoft/typescript-go/external/lsp/lsproto"
	"github.com/microsoft/typescript-go/external/testutil"
)

func TestCompletionsInExport_invalid(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `function topLevel() {}
if (!!true) {
  const blockScoped = 0;
  export { /**/ };
}`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyCompletions(t, "", &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &DefaultCommitCharacters,
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Exact: []fourslash.CompletionsExpectedItem{
				"topLevel",
				&lsproto.CompletionItem{
					Label:    "type",
					SortText: PtrTo(string(ls.SortTextGlobalsOrKeywords)),
				},
			},
		},
	})
}
