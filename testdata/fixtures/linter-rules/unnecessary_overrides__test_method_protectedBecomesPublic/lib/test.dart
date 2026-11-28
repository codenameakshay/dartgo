import 'package:meta/meta.dart';
class A {
  @protected
  num m(int v) => 7;
}
class C extends A {
  @override
  num m(int v) => super.m(v);
}
