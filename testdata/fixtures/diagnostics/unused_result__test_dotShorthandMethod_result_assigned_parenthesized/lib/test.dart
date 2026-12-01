import 'package:meta/meta.dart';

class A {
  @useResult
  static A make() => A();
}

void f() {
  A value = (.make());
  print(value);
}
