void f() {
  void g<T extends U, U, V extends U>(T x, U y, V z) {}
}
