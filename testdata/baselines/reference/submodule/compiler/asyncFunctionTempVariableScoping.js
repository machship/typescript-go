//// [tests/cases/compiler/asyncFunctionTempVariableScoping.ts] ////

//// [asyncFunctionTempVariableScoping.ts]
// https://github.com/machship/TypeScript/issues/19187

async ({ foo, bar, ...rest }) => bar(await foo);

//// [asyncFunctionTempVariableScoping.js]
// https://github.com/machship/TypeScript/issues/19187
async ({ foo, bar, ...rest }) => bar(await foo);
