class C {
  int call(int value) => value;
}
void g(int Function(int) value) {}
void f(C c) {
  g(c);
}
