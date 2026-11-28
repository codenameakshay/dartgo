class A(int x) {
  A.named(int x);
}

augment class A {
  augment A.named(int x) : this(x);
}
