class A {
  A.named(int p1, {required int n1, int? n2});
}
class B.named(super.p1) extends A {
  this : super.named(n2: 1);
}
