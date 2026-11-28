class A {
  int a, b;
  A(this.a, this.b);
}
class C extends A {
  int c, d;
  C(int c, int d)
      : this.c = c,
        this.d = d,
        super(1, 2);
}
