import 'dart:async';

FutureOr<Iterable<int>?> f() sync* {
  yield 3.14;
  yield '2';
  yield Future<int>.value(0);
}
