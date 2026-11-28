class C {
  C([@Deprecated.optional() int? p]);
  C.two() : this();
  C.three() : this.two();
}
