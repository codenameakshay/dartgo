class C {
  static C m<T>() => C();
}

C f() {
  return .m<int>();
}
