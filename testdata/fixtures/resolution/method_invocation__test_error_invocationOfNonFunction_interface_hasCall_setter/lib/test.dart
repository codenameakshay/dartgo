class C {
  set call(void Function() _) {}
}

void f(C c) {
  c();
}
