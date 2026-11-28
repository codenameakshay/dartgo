extension E<T> on int {
  void foo() {}
}

void f() {
  E<bool, int>(0).foo();
}
