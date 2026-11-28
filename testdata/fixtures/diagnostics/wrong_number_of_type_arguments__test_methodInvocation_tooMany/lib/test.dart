void f(C c) {
  c.g<int, String>();
}
class C {
  void g<T>() {}
}
