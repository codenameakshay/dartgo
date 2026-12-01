import 'package:meta/meta.dart';
import '' as self;

class A {
  @useResult
  static int get foo => 0;
}

void f() {
  self.A.foo;
}
