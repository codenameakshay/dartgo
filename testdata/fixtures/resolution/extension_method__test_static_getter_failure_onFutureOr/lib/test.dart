import 'dart:async';

extension E on FutureOr<int> {
  static int get foo => 0;
}

void f() {
  FutureOr.foo;
}
