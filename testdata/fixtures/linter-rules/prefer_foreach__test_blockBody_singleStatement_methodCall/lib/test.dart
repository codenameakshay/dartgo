class C {
  void f(int o) {}

  void foo(List<int> list) {
    for (final a in list) {
      f(a);
    }
  }
}
