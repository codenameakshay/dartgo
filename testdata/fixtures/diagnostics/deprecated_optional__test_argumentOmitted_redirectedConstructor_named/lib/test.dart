class C {
  C.one([@Deprecated.optional() int? p]);
  C.two() : this.one();
}
