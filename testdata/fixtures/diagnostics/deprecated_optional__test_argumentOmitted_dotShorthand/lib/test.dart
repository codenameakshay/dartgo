class C {
  static C m({@Deprecated.optional() int? p}) => C();
}

C f() {
  return .m();
}
