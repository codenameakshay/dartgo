class C {
  void f() {
    void g<T>() {
      void h<T>() {}
    }
  }
}
