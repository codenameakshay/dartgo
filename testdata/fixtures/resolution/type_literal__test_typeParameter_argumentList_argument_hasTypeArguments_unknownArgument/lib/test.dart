class C<T> {
  void f(Type x) {}
  void g() {
    f(T<Missing>);
  }
}
