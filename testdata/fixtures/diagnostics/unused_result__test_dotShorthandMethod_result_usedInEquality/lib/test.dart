import 'package:meta/meta.dart';

class A {
  @useResult
  static A make() => A();
}

bool f(A value) => value == .make();
