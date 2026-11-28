class C {
  void call<T extends num>() {}
}

void f(C c) {
  c<String>();
}
