import 'dart:async';
void f(C c) {
  unawaited(-c);
}
class C {
  Future<void> operator -() => Future.value();
}
