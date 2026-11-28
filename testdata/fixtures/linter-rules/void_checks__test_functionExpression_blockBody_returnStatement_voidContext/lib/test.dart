void f() {
  void g(Function p) {}
  g(() async {
    return 1;
  });
}
