import 'package:meta/meta.dart';

class A {
  @useResult
  static A Function() get factory => A.new;
}

void f() {
  A value = .factory();
  print(value);
}
