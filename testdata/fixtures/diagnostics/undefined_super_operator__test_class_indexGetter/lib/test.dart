class A {}
class B extends A {
  operator [](index) {
    return super[index + 1];
  }
}
