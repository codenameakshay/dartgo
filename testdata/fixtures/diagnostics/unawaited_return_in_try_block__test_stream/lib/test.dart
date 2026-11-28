import 'dart:async';

Stream<int> foo() async* {
  try {
    yield 42;
    return Future.value(42);
  } catch (_) {}
}
