class A {
  void m1(List<int> list) {
    list.forEach((e) {
      this.m2(e);
    });
  }
  void m2(int x) {}
}
