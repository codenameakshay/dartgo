class A {
  A({int? n1});
}
class B extends A {
  B({super.n1}) : super(n1: 1);
}
