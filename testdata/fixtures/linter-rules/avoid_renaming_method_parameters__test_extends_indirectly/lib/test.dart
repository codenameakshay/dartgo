class A {
  void m(int p) {}
}
class B extends A {}
class C extends B {
  @override
  void m(int q) {}
}
