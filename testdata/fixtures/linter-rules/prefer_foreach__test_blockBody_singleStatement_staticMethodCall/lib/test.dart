void f(List<int> list) {
  for (final a in list) {
    C.f(a);
  }
}
class C {
  static void f(int a) {}
}
