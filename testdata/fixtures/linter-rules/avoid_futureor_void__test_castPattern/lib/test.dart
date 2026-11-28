import 'dart:async';

f() {
  // ignore: unnecessary_cast_pattern
  var [Object? x as FutureOr<void>] = [1];
  return x;
}
