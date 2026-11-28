class A {
  void m({covariant A a}) {}
}

class B extends A {
  void m({B a}) {}
}
