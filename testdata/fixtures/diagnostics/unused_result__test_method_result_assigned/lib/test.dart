import 'package:meta/meta.dart';

class A {
  @useResult
  int foo() => 0;
}

void f(int bar) {
  bar = A().foo();
}
