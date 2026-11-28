import 'dart:async';
void f(A a) {
  a.x = Future.value();
}
class A {
  FutureOr<void> x;
  A(this.x);
}
