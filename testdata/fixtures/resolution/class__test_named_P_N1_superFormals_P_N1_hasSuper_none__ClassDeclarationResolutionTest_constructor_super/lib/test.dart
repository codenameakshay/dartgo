class A {
  A.named(int p1, {required int n1});
}
class B extends A {
  B.named(super.p1, {required super.n1}) : super.named();
}
