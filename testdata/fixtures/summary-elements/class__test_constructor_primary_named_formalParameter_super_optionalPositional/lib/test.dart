class A {
  A.named(int a, double b);
}

class B([String o1, super.a, String o2, super.b]) extends A {
  this : super.named();
}
