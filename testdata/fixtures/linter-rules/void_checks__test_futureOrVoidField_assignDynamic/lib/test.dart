import 'dart:async';
void f(A a, dynamic p) {
  a.x = p; // OK
}
class A {
  FutureOr<void> x;
  A(this.x);
}
