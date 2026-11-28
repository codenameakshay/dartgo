extension E<T extends ({int foo})> on T {
  void f() {
    foo;
  }
}
