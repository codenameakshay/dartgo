extension E<S, T> on int {
  void foo() {}
}

void f() {
  E<bool>(0).foo();
}
