import 'package:meta/meta.dart';

class A {
  @useResult
  A.named();
}

void consume(A value) {}

void f() {
  consume(.named());
}
