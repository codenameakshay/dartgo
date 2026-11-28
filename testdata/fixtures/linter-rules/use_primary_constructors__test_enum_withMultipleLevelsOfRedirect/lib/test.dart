enum E {
  a.e(), b.f(), c.g();

  E.e();
  E.f() : this.e();
  E.g() : this.f();
}
