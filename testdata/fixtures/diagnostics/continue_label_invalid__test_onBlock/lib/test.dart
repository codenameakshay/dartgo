void f() {
  L:
  {
    for (var i in []) {
      continue L;
    }
  }
}
