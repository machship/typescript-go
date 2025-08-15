//// [tests/cases/conformance/externalModules/exportNonInitializedVariablesInIfThenStatementNoCrash1.ts] ////

//// [exportNonInitializedVariablesInIfThenStatementNoCrash1.ts]
// https://github.com/machship/TypeScript/issues/59373

if (true)
export const cssExports: CssExports;
export default cssExports;


//// [exportNonInitializedVariablesInIfThenStatementNoCrash1.js]
"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
// https://github.com/machship/TypeScript/issues/59373
if (true)
    export const cssExports;
exports.default = exports.cssExports;
