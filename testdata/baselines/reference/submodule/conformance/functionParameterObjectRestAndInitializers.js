//// [tests/cases/conformance/functions/functionParameterObjectRestAndInitializers.ts] ////

//// [functionParameterObjectRestAndInitializers.ts]
// https://github.com/machship/TypeScript/issues/47079

function f({a, ...x}, b = a) {
    return b;
}

function g({a, ...x}, b = ({a}, b = a) => {}) {
    return b;
}


//// [functionParameterObjectRestAndInitializers.js]
// https://github.com/machship/TypeScript/issues/47079
function f({ a, ...x }, b = a) {
    return b;
}
function g({ a, ...x }, b = ({ a }, b = a) => { }) {
    return b;
}
