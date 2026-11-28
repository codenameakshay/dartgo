import 'dart:async';

void foo() {
  // ignore: unnecessary_cast
  FutureOr<int> _ = g() as Future<int>;
}

Future<int> g() async => 0;
