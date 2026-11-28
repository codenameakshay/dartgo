import 'dart:async';
void f(C c) {
  unawaited(c + c);
}
class C {
  Future<void> operator +(C c) => Future.value();
}
