class A {
  const A();
}

class B extends A {
  const B();
  static B member() => B();
  bool test() => super != .member();
}
