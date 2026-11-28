class C {
  void f() {
    void g() {
      void h<T>() {}
    }
  }
  void i<T>() {}
}
