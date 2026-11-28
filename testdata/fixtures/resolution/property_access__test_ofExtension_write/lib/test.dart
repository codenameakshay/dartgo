class A {}

extension E on A {
  set foo(int _) {}
}

void f() {
  A().foo = 1;
}
