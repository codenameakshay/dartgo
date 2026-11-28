class C {
  factory C() = D;
  C._();
}

class D extends C {
  D() : super._();
}
