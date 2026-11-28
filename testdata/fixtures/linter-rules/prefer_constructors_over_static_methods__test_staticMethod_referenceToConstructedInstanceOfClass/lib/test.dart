class A {
  A.named();
  static A instanceM() {
    final a = A.named();
    return a;
  }
}
