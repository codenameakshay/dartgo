class A {
  void a() {
    if (this is B) {
      var b = 0;
      this.b();
      print(b);
    }
  }
}

class B extends A {
  void b() {}
}
