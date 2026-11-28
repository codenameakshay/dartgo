class C {
  C getInstance(C? c) {
    return c == null ? this : c;
  }
}
