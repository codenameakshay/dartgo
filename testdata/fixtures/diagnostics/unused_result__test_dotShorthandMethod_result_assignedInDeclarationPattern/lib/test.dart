import 'package:meta/meta.dart';

class A {
  final int value;

  A(this.value);

  @useResult
  static A make() => A(0);
}

void f() {
  var A(:value) = .make();
  print(value);
}
