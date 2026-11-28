class A {
  int i = 0;
}

extension type E(A a) implements A {
  int get i => 1;
}
