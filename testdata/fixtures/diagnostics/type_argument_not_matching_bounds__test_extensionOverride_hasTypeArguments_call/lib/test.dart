extension E<T extends num> on int {
  void call() {}
}

void f() {
  E<String>(0)();
}
