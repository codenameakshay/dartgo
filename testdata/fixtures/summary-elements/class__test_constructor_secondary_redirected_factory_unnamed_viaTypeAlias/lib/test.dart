typedef A = C;

class B {
  factory B() = A;
  B._();
}

class C extends B {
  C() : super._();
}
