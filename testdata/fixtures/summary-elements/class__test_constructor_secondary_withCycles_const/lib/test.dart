class C {
  final x;
  const C() : x = const D();
}

class D {
  final x;
  const D() : x = const C();
}
