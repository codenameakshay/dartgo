void m1() {}
class C {
  void m1() {}
}
class D extends C {
  void m2() {
    this.m1();
  }
}
