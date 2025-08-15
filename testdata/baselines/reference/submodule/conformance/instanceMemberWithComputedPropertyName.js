//// [tests/cases/conformance/classes/propertyMemberDeclarations/instanceMemberWithComputedPropertyName.ts] ////

//// [instanceMemberWithComputedPropertyName.ts]
// https://github.com/machship/TypeScript/issues/30953
"use strict";
const x = 1;
class C {
    [x] = true;
    constructor() {
        const { a, b } = { a: 1, b: 2 };
    }
}

//// [instanceMemberWithComputedPropertyName.js]
// https://github.com/machship/TypeScript/issues/30953
"use strict";
const x = 1;
class C {
    [x] = true;
    constructor() {
        const { a, b } = { a: 1, b: 2 };
    }
}
