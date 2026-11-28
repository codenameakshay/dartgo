class A {
  bool? f;
  A() {
    assert(()
    {
      f = true;
      return false;
    });
  }
}
