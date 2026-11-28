class A {
  A.named({required int n1});
}
class B extends A {
  B.named({required super.n1}) : super.named(n1: 0);
}
