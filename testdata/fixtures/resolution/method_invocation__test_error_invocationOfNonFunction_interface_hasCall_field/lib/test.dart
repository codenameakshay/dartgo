class C {
  void Function() call = throw Error();
}

void f(C c) {
  c();
}
