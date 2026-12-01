import 'package:meta/meta.dart';

class A {
  final int value;

  A(this.value);

  @useResult
  static A get instance => A(0);
}

void f() {
  var A(:value) = .instance;
  print(value);
}
