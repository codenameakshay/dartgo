class C {
  C getInstance(C? c) {
    if (c == null) return this;
    return c;
  }
}
