package fourslash_test

import (
	"testing"

	"github.com/machship/typescript-go/external/fourslash"
	"github.com/machship/typescript-go/external/testutil"
)

func TestIntellisenseInObjectLiteral(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `var x = 3;

class Foo {
    static something() {
        return { "prop": /**/x };
    }
}`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyQuickInfoAt(t, "", "var x: number", "")
}
