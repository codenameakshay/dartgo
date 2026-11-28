class A {
  set _s(int x) {
    if (x > 5) {
      _s = x - 1;
    }
  }
}
