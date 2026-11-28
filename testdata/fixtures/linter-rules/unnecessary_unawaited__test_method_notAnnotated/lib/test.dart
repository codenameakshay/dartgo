import 'dart:async';
void f(C c) {
  unawaited(c.m());
}
class C {
  Future<void> m() => Future.value();
}
