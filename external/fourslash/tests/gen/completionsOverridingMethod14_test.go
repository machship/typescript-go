package fourslash_test

import (
	"testing"

	"github.com/machship/typescript-go/external/fourslash"
	. "github.com/machship/typescript-go/external/fourslash/tests/util"
	"github.com/machship/typescript-go/external/ls"
	"github.com/machship/typescript-go/external/lsp/lsproto"
	"github.com/machship/typescript-go/external/testutil"
)

func TestCompletionsOverridingMethod14(t *testing.T) {
	t.Parallel()
	t.Skip()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `// @Filename: a.ts
// @strictNullChecks: true
// @newline: LF
interface IFoo {
    foo?(arg: string): number;
}
class Foo implements IFoo {
    /**/
}`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyCompletions(t, "", &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &[]string{},
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{
				&lsproto.CompletionItem{
					Label:      "foo",
					InsertText: PtrTo("foo(arg: string): number {\n}"),
					FilterText: PtrTo("foo"),
					SortText:   PtrTo(string(ls.SortTextLocationPriority)),
				},
			},
		},
	})
}
