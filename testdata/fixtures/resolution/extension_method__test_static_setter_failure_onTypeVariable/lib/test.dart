extension E<X extends String> on X {
  static void set foo(int value) {}
}

void f() {
  String.foo = 0;
}
