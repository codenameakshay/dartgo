import 'package:meta/meta.dart';

class A {
  @useResult
  (int, int) foo() => (0, 0);
}

void f(A a, int bar, int baz) {
  (bar, baz) = a.foo();
}
