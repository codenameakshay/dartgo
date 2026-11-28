class A {
  void m1() {
    if (true) {
      // ignore: unused_element
      void m2() {}
      this.m2();
    }
  }
  void m2() {}
}
