class C {
  int? f;
  C({int? f}) : f = f ?? 7 {
    assert(f != null);
  }
}
