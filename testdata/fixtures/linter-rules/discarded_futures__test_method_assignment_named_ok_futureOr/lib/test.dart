import 'dart:async';

void f({required FutureOr<int> fn}) {}

void foo() {
  f(fn: g());
}

Future<int> g() async => 0;
