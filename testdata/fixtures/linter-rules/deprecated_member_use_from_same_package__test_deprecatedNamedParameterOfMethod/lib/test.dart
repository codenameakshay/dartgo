class C {
  void f({@deprecated int? p}) {}

  void g() => f(p: 1);
}
