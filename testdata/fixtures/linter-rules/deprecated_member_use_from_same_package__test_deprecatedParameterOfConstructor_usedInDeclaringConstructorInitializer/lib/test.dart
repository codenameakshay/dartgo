class C {
  C({@deprecated int? p}) : assert(p == null || p > 0);
}
