class A {
  A.named(int p1, {int? n1});
}
class B extends A {
  B.named(super.p1) : super.named(n1: 1);
}
