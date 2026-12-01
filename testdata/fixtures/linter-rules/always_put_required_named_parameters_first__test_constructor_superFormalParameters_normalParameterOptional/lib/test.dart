class A {
  A({required int a, int? b});
}
class B extends A {
  B({required super.a, int? c, required int d});
}
