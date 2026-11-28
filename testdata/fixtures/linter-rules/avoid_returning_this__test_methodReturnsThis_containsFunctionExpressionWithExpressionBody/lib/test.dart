class A {
  int x = 1;
  A m() {
    int a() => 1;
    x = a();
    return this;
  }
}
