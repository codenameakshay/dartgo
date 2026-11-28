class A {
  A(int a, int b);
}

class B extends A {
  B(super.b) : super(0);
}
