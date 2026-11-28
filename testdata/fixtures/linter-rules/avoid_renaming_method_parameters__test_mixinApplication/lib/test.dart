mixin M {
  void m(int p) {}
}
abstract class C = Object with M;
class D extends C {
  @override
  void m(int q) {}
}
