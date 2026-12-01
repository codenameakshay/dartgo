import 'package:meta/meta.dart';

class A {
  void operator []=(int index, int value) {}
}

@useResult
A receiver() => A();

@useResult
int index() => 0;

void f() {
  receiver()[index()] = 1;
}
