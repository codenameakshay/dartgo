class A {
  A.named(int p1, int p2);
}
class B extends A {
  B.named(super.p1) : super.named(0);
}
