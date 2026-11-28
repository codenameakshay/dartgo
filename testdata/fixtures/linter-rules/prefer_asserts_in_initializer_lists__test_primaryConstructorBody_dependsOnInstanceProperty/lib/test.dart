class C(var int x) {
  int get y => x;
  this {
    assert(y > 0);
  }
}
