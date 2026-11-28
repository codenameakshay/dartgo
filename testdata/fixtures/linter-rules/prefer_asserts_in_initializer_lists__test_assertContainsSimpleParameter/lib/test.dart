class C {
  int? f;
  factory C({int? f}) {
    assert(f != null);
    return C.named();
  }
  C.named();
}
