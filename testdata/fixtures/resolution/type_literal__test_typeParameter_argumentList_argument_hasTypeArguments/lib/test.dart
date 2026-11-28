class C<T> {
  void f(Object? x) {}
  void g() {
    f(T<int>);
  }
}
