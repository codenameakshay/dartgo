class A {
  A({required int a, int? b});
}
class B extends A {
  B({required int c, required super.a, super.b});
}
