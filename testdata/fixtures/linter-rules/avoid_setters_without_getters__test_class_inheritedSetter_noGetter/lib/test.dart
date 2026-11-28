class A {
  // ignore: avoid_setters_without_getters
  set x(int value) {}
}
class B extends A {
  @override
  set x(int value) {}
}
