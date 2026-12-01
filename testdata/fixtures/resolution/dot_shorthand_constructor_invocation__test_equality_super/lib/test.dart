class A {
  const A();
}

class B extends A {
  const B.named();
  bool test() => super == .named();
}
