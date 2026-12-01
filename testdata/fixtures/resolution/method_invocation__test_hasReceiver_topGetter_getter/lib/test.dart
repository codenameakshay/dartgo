class C {
  void Function() get m => () {};
}

C get c => C();

void f() {
  c.m();
}
