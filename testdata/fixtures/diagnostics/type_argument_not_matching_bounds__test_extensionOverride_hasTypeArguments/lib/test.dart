extension E<T extends num> on int {
  void foo() {}
}

void f() {
  E<String>(0).foo();
}
