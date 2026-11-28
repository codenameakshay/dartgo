import 'dart:async';
void f(A a, FutureOr<void> p) {
  a.x = p;
}
class A {
  FutureOr<void> x;
  A(this.x);
}
