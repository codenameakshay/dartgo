class A {
  const A();
}

class B extends A {
  const B();
  static const member = B();
  bool test() => super == .member;
}
