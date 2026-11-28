extension E<X extends String> on X {
  static int get foo => 0;
}

void f() {
  String.foo;
}
