class C {}
Map<int, Object> f(bool b) {
  return {if (b) 1: C else 2: int};
}
