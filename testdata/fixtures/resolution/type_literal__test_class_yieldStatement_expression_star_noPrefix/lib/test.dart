import 'dart:async';
class C {}
Stream<Type> f() async* {
  yield* C;
}
