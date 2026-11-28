import 'dart:async';
void f(A a) {
  a.x = 1;
}
class A {
  FutureOr<void> x;
  A(this.x);
}
