import 'dart:async';

void f(FutureOr<int> _) {}

void foo() {
  f(g());
}

Future<int> g() async => 0;
