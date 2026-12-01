import 'package:meta/meta.dart';

class A {
  @useResult
  static A get instance => A();
}

void consume(A value) {}

void f() {
  consume(.instance);
}
