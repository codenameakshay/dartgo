extension E on Never {
  static void set foo(int value) {}
}

void f() {
  Never.foo = 0;
}
