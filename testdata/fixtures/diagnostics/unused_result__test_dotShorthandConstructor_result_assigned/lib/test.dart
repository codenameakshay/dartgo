import 'package:meta/meta.dart';

class A {
  @useResult
  A.named();
}

void f() {
  A value = .named();
  print(value);
}
