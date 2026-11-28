extension E<T extends num> on T {
  void foo() {}
}

f(String s) {
  E(s).foo();
}
