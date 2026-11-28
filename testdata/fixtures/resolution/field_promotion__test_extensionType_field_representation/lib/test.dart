extension type A(int? _it) {}

void f(A a) {
  if (a._it != null) {
    a._it;
  }
}
