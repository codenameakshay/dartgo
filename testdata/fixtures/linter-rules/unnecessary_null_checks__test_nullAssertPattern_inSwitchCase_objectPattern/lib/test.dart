class X {
  const X(this.number);
  final int? number;
}
void f(X x) {
  if (x case X(number: final n!)) {
    print(n);
  }
}
