extension E on Never {
  static int get foo => 0;
}

void f() {
  Never.foo;
}
