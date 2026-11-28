class A {
  set x(other) {}
}
class C extends A {
  @override
  set x(other) {
    super.x = other;
  }
}
