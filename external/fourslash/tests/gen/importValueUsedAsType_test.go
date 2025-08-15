package fourslash_test

import (
	"testing"

	"github.com/microsoft/typescript-go/external/fourslash"
	"github.com/microsoft/typescript-go/external/testutil"
)

func TestImportValueUsedAsType(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `/**/
module A {
    export var X;
    import Z = A.X;
    var v: Z;
}`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.GoToMarker(t, "")
	f.Insert(t, " ")
}
