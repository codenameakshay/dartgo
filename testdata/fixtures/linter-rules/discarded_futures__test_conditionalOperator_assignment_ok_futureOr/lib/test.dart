import 'dart:async';

void foo() {
  FutureOr<int> _ = 1 == 1 ? g() : Future.value(1);
}

Future<int> g() async => 0;
