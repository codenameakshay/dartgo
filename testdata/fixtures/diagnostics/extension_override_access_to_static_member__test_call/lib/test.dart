extension E on int {
  static void call() {}
}

void f() {
  E(0)();
}
