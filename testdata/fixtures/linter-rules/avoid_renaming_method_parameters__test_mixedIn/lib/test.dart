mixin M {
  void m(int p) {}
}
class C with M {
  @override
  void m(int q) {}
}
