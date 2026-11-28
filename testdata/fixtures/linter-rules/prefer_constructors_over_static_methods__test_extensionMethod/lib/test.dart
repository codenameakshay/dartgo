class A {
  A.named();
}
extension E on A {
  static A foo() => A.named();
}
