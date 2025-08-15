package fourslash_test

import (
	"testing"

	"github.com/microsoft/typescript-go/external/fourslash"
	"github.com/microsoft/typescript-go/external/testutil"
)

func TestEnumAddition(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `module m { export enum Color { Red } }
var /**/t = m.Color.Red + 1;`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyQuickInfoAt(t, "", "var t: number", "")
}
