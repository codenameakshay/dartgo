extension E on int {
  void foo() {}
}

void f() {
  E<int>(0).foo();
}
