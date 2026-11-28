class C {
  int p;
  C(this.p);
}

class D(int p) extends C {
  this : super(p);
}
