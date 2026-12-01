class C {
  int x = 0;
}

void f() {
  new C()?.x = 0;
}
