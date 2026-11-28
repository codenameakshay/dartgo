import 'package:meta/meta.dart' show mustBeConst;

void f(A a) {
  var b = A();
  a += b;
}

class A {
  A operator +(@mustBeConst A other) => this;
}
