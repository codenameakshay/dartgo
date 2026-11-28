import 'dart:async';

void foo() {
  Future<int>? variable;
  FutureOr<int> _ = variable ?? g();
}

Future<int> g() async => 0;
