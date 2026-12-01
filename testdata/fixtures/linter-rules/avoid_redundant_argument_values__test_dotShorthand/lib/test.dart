class C {
  static C other({foo = true}) => C();
}
C c = .other(foo: true);
