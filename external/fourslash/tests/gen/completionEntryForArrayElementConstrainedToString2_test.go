package fourslash_test

import (
	"testing"

	"github.com/machship/typescript-go/external/fourslash"
	. "github.com/machship/typescript-go/external/fourslash/tests/util"
	"github.com/machship/typescript-go/external/testutil"
)

func TestCompletionEntryForArrayElementConstrainedToString2(t *testing.T) {
	t.Parallel()
	t.Skip()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `declare function test<T extends 'a' | 'b'>(a: { foo: T[] }): void

test({ foo: ['a', /*ts*/] })`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyCompletions(t, []string{"ts"}, &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &[]string{},
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{
				"\"a\"",
				"\"b\"",
			},
		},
	})
}
