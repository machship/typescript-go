package fourslash_test

import (
	"testing"

	"github.com/microsoft/typescript-go/external/fourslash"
	. "github.com/microsoft/typescript-go/external/fourslash/tests/util"
	"github.com/microsoft/typescript-go/external/ls"
	"github.com/microsoft/typescript-go/external/lsp/lsproto"
	"github.com/microsoft/typescript-go/external/testutil"
)

func TestCompletionListForExportEquals(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `// @Filename: /node_modules/foo/index.d.ts
export = Foo;
declare var Foo: Foo.Static;
declare namespace Foo {
    interface Static {
        foo(): void;
    }
}
// @Filename: /a.ts
import { /**/ } from "foo";`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyCompletions(t, "", &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &DefaultCommitCharacters,
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Exact: []fourslash.CompletionsExpectedItem{
				"foo",
				"Static",
				&lsproto.CompletionItem{
					Label:    "type",
					SortText: PtrTo(string(ls.SortTextGlobalsOrKeywords)),
				},
			},
		},
	})
}
