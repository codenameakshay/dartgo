int f(String value) => 0;
const Function untyped = f;
const v = (untyped).call;
