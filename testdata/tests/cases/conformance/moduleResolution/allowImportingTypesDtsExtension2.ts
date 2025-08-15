// @strict: true
// @verbatimModuleSyntax: true,false
// @noUncheckedSideEffectImports: true,false
// @noEmit: true
// @noTypesAndSymbols: true

// https://github.com/machship/typescript-go/issues/1190

// @filename: /types.d.ts
export type MyType = { foo: string; };

// @filename: /index.ts
import "./types.d.ts";
