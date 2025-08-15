package fourslash_test

import (
	"testing"

	"github.com/microsoft/typescript-go/external/fourslash"
	"github.com/microsoft/typescript-go/external/testutil"
)

func TestQuickInfoOnClosingJsx(t *testing.T) {
	t.Parallel()
	t.Skip()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `// @Filename: foo.tsx
let x = <div>
    /*$*/</div >`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.GoToMarker(t, "$")
	f.VerifyNotQuickInfoExists(t)
}
