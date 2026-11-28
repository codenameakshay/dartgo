class A {
  A(int p1, {required int n1, int? n2});
}
class B extends A {
  B(super.p1, {super.n2}) : super(n1: 1);
}
