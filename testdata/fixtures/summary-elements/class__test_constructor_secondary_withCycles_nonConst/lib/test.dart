class C {
  final x;
  C() : x = new D();
}

class D {
  final x;
  D() : x = new C();
}
