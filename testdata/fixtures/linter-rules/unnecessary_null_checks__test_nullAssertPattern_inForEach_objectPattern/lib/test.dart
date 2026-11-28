class X {
  const X(this.number);
  final int? number;
}
void f(List<X> list) {
  for (final X(number: n!) in list) {
    print(n);
  }
}
