class X {
  const X(this.number);
  final int? number;
}
void f(X x) {
  final (X(number: n!)) = x;
  print(n);
}
