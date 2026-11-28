import 'dart:async';

class A {
  A({required FutureOr<int> fn});
}

void foo() {
  A(fn: g());
}

Future<int> g() async => 0;
