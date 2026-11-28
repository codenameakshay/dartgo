void f(C c) {
  c.g<int>();
}
class C {
  void g<T, U>() {}
}
