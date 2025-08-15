//// [tests/cases/compiler/declarationEmitClassSetAccessorParamNameInJs.ts] ////

//// [foo.js]
// https://github.com/machship/TypeScript/issues/55391

export class Foo {
    /**
     * Bar.
     *
     * @param {string} baz Baz.
     */
    set bar(baz) {}
}




//// [foo.d.ts]
// https://github.com/machship/TypeScript/issues/55391
export declare class Foo {
    /**
     * Bar.
     *
     * @param {string} baz Baz.
     */
    set bar(baz: string);
}
