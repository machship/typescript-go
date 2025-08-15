package fourslash_test

import (
	"testing"

	"github.com/microsoft/typescript-go/external/fourslash"
	"github.com/microsoft/typescript-go/external/testutil"
)

func TestGoToDefinitionRest(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `interface Gen {
    x: number;
    /*1*/parent: Gen;
    millenial: string;
}
let t: Gen;
var { x, ...rest } = t;
rest.[|/*2*/parent|];`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyBaselineGoToDefinition(t, "2")
}
