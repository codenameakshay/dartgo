import 'package:meta/meta.dart';

class A() {
  @useResult
  this;
}

void f() {
  A();
}
