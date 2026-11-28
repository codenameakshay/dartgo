import 'package:meta/meta.dart';

class A {
  @useResult
  A();
}

void f() {
  A();
}
