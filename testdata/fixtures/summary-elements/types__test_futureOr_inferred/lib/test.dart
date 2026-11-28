import "dart:async";

FutureOr<int> f() => null;
var x = f();
var y = x.then((z) => z.asDouble());
