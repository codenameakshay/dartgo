class A {
  void a() {
    if (this is B) {
      this.b();
    }
  }
}

class B extends A {
  void b() {}
}
