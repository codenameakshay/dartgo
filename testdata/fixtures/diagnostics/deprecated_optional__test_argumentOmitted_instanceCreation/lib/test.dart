class C {
  C([@Deprecated.optional() int? p]);
}

void f() {
  C();
}
