class A {
  int x = 1;
  A m() {
    final a = () {
      return 1;
    };
    x = a();
    return this;
  }
}
