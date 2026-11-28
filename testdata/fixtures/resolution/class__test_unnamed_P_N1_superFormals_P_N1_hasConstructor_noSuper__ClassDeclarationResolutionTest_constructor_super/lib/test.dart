class A {
  A(int p1, {required int n1});
}
class B extends A {
  B(super.p1, {required super.n1});
}
