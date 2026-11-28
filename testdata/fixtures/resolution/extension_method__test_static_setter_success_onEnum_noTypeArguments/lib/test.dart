enum A { element; }

extension E on A {
  static void set foo(int value) {}
}

void f() {
  A.foo = 0;
}
