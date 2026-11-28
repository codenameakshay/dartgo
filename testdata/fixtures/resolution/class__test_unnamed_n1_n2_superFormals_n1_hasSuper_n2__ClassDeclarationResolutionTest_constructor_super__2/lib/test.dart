class A {
  A({int? n1, int? n2});
}
class B extends A {
  B({super.n1}) : super(n2: 2);
}
