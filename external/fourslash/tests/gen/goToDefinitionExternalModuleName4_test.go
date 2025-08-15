package fourslash_test

import (
	"testing"

	"github.com/machship/typescript-go/external/fourslash"
	"github.com/machship/typescript-go/external/testutil"
)

func TestGoToDefinitionExternalModuleName4(t *testing.T) {
	t.Parallel()

	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `// @Filename: b.ts
import n = require('unknown/*1*/');`
	f := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	f.VerifyBaselineGoToDefinition(t, "1")
}
