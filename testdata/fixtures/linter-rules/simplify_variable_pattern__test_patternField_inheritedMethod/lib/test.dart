class A {
  void m() {}
}
class B extends A {}

void f(Object o) {
  if (o case B(m:var m)) {}
}
