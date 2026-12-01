import 'package:meta/meta.dart';

class A {
  @useResult
  static A make() => A();
}

void consume(A value) {}

void f() {
  consume(.make());
}
