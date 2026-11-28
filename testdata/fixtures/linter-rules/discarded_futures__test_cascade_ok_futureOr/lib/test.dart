import 'dart:async';

void foo() {
  FutureOr<int> _ = g()..hashCode;
}

Future<int> g() async => 0;
