class C {
  static C get instance => C();
  set value(int value) {}
}
void f() {
  C.instance.value = 1;
}
