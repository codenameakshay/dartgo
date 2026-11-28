import 'package:meta/meta.dart';

class A {
  int a;
  A(this.a);
}
f() {
  var A(a: b) = g();
  print(b);
}

@useResult
A g() => A(1);
