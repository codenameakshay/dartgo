class B {
  const B(_);
}

class C extends B {
  static const a;
  const C() : super(a);
}
