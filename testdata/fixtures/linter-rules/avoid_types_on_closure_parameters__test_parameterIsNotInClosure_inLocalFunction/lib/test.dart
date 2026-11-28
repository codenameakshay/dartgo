void f(List<int> list) {
  list.map((e) {
    void g(int p) {}
    return g(e);
  });
}
