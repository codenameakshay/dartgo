import 'package:meta/meta.dart';

class A {
  @useResult
  (int, int) foo() => (0, 0);
}

void f(A a) {
  var (bar, baz) = a.foo();
  print(bar + baz);
}
