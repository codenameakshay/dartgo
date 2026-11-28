class A {}
class B extends A {
  operator []=(index, value) {
    super[index] = 0;
  }
}
