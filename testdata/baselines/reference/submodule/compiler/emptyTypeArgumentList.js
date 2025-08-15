//// [tests/cases/compiler/emptyTypeArgumentList.ts] ////

//// [emptyTypeArgumentList.ts]
function foo<T>() { }
foo<>();

// https://github.com/machship/TypeScript/issues/33041
function noParams() {}
noParams<>();

//// [emptyTypeArgumentList.js]
function foo() { }
foo();
// https://github.com/machship/TypeScript/issues/33041
function noParams() { }
noParams();
