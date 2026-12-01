class C {
  void m({@Deprecated.optional() int? p}) {}
}

void f(C c) {
  c..m();
}
