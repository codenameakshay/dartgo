class A {}
class B extends A {
  operator +(value) {
    return super + value;
  }
}
