class A {
  A({required int n1, required int n2});
}
class B extends A {
  B({required super.n1}) : super(n2: 2);
}
