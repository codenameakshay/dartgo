class C {
  C();
  factory C.two() = D.two;
}

class D extends C {
  D();
  factory D.two() = E;
}

class E extends D {
  E({@Deprecated.optional() int? p});
}
