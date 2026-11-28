import 'package:meta/meta.dart' show mustBeConst;

void f(A a) {
  const b = A();
  a += b;
}

class A {
  const A();

  A operator +(@mustBeConst A other) => this;
}
