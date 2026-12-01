import 'package:meta/meta.dart';

class A {
  A get b => this;
  @useResult
  int get foo => 0;
}

void f(A a) {
  a.b.foo;
}
