class C {
  final bool x;
  const C(this.x);
}
const C a = C(true);
const C b = C(false || a.x);
