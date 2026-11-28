import 'dart:async';

FutureOr<Stream<int>?> f() async* {
  yield 3.14;
  yield '2';
  yield Future<int>.value(0);
}
