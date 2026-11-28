import 'dart:async';

class A {
  A(FutureOr<int> _);
}

void foo() {
  A(g());
}

Future<int> g() async => 0;
