import 'dart:async';
void f(A a) {
  a.x = null; // OK
}
class A {
  FutureOr<void> x;
  A(this.x);
}
