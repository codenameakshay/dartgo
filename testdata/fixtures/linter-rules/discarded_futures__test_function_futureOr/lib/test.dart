import 'dart:async';

void f() {
  g();
}

FutureOr<int> g() async => 0;
