//// [tests/cases/conformance/expressions/optionalChaining/optionalChainingInArrow.ts] ////

//// [optionalChainingInArrow.ts]
// https://github.com/machship/TypeScript/issues/41814
const test = (names: string[]) =>
    // single-line comment
    names?.filter(x => x);


//// [optionalChainingInArrow.js]
// https://github.com/machship/TypeScript/issues/41814
const test = (names) => 
// single-line comment
names === null || names === void 0 ? void 0 : names.filter(x => x);
