class A {
  A.named();
  static A? staticM() => 1 == 1 ? null : A.named();
}
