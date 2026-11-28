void f(D d, List<int> list) {
  for (final a in list) {
    d.f(a);
  }
}
class D {
  void f(int a) {}
}
