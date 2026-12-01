class C {
  T call<T>(T value) => value;
}
void g(int Function(int) value) {}
void f(C c) {
  g(c<int>);
}
