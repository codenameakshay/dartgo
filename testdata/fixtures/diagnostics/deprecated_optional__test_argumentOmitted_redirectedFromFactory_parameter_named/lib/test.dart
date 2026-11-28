class C {
  C();
  factory C.two() = D;
}

class D extends C {
  D({@Deprecated.optional() int? p});
}
