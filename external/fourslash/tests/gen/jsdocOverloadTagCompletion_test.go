package fourslash_test

import (
	"testing"

	"github.com/microsoft/typescript-go/external/fourslash"
	. "github.com/microsoft/typescript-go/external/fourslash/tests/util"
	"github.com/microsoft/typescript-go/external/testutil"
)

func TestJsdocOverloadTagCompletion(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `// @allowJS: true
// @checkJs: true
// @filename: /a.js
/**
 * @/**/
 */`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyCompletions(t, "", &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &DefaultCommitCharacters,
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{
				"overload",
			},
		},
	})
}
