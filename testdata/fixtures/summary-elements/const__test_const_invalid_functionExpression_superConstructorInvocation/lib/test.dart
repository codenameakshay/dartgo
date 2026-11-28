class A {
  const A(Object a, Object b);
}

class B extends A {
  const B() : super(0, () => 0);
}
