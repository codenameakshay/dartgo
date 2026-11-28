class A {
  A.named(int p1, {required int n1, int? n2});
}
class B extends A {
  B.named(super.p1) : super.named(n2: 1);
}
