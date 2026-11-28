void f() {
  const a = A(0);
}
extension type const A(int i) {
  static const zero = A(0);
}
