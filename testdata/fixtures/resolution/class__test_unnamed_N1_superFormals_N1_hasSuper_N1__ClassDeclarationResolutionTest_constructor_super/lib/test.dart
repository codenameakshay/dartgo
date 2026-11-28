class A {
  A({required int n1});
}
class B extends A {
  B({required super.n1}) : super(n1: 0);
}
