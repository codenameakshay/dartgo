class A {
  A(int p1, {int? n1});
}
class B extends A {
  B({super.n1}) : super(0);
}
