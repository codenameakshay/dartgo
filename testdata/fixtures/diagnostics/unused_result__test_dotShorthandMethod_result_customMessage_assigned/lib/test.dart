import 'package:meta/meta.dart';

class A {
  @UseResult('The result must be retained.')
  static A make() => A();
}

void f() {
  A value = .make();
  print(value);
}
