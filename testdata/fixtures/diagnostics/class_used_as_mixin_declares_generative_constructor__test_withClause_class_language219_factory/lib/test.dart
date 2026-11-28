// @dart = 2.19
class A {
  factory A() => throw 0;
}
class B extends Object with A {}
