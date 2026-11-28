import 'package:meta/meta.dart';

class A {
  @useResult
  int foo() => 0;
}

void f(A a) {
  var bar = a.foo();
  print(bar);
}
