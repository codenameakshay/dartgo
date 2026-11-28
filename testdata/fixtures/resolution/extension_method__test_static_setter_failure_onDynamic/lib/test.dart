extension E on dynamic {
  static void set foo(int value) {}
}

void f() {
  dynamic.foo = 0;
}
