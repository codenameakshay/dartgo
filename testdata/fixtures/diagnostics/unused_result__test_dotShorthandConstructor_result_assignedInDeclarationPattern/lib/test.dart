import 'package:meta/meta.dart';

class A {
  final int value;

  @useResult
  A.named(this.value);
}

void f() {
  var A(:value) = .named(0);
  print(value);
}
