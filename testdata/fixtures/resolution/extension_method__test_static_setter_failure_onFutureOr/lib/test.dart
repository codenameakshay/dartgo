import 'dart:async';

extension E on FutureOr<int> {
  static void set foo(int value) {}
}

void f() {
  FutureOr.foo = 0;
}
