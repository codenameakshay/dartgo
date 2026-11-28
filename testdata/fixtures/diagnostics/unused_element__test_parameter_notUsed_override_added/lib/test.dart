class A {
  void _m() {}
}
class B implements A {
  void _m([int? a]) {}
}
f() => A()._m();
