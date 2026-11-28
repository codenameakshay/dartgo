class A {
  String? p;
  A(this.p) : assert(p != null);
  A.a(this.p) : assert(null != p);
}
