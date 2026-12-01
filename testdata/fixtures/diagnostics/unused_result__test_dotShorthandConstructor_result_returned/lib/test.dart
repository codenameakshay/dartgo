import 'package:meta/meta.dart';

class A {
  @useResult
  A.named();
}

A f() => .named();
