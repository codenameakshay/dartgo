extension E on dynamic {
  static int get foo => 0;
}

void f() {
  dynamic.foo;
}
