void f() {
  void g([@Deprecated.optional() int? p]) {}
  g();
}
