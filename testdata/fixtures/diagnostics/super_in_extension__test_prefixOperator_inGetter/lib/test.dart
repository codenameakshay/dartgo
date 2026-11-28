class C {
  C operator-() => this;
}
extension E on C {
  C get negated => -super;
}
