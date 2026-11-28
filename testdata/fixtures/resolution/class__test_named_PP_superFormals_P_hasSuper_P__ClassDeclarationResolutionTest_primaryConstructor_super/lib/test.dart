class A {
  A.named(int p1, int p2);
}
class B.named(super.p1) extends A {
  this : super.named(0);
}
