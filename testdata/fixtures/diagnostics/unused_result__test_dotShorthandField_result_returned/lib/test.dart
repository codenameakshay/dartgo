import 'package:meta/meta.dart';

class A {
  @useResult
  static A instance = A();
}

A f() => .instance;
