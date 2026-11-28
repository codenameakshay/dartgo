import 'package:meta/meta.dart';

class A {
  @useResult
  A();
}

void f() {
  var bar = A();
  print(bar);
}
