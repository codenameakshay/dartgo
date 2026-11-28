class A {
  A(int p1, {required int n1});
}
class B extends A {
  B({required super.n1}) : super(0);
}
