class A {
  A({int? n1, int? n2, int? n3});
}
class B extends A {
  B({super.n1, super.n2}) : super(n3: 3);
}
