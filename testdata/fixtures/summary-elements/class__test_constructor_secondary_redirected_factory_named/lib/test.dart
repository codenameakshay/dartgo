class C {
  factory C() = D.named;
  C._();
}

class D extends C {
  D.named() : super._();
}
