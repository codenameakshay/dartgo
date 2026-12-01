import 'package:meta/meta.dart';

class A {
  @useResult
  static A get instance => A();
}

void f() {
  A value = .instance;
  print(value);
}
