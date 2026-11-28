class A {
  A({int? n1, required int n2});
}
class B extends A {
  B({super.n1, required super.n2});
}
