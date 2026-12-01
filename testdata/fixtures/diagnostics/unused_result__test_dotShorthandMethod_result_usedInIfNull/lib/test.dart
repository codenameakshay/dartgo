import 'package:meta/meta.dart';

class A {
  @useResult
  static A make() => A();
}

A f(A? value) => value ?? .make();
