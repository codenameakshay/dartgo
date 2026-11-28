class A {
  final dynamic value;
  const A(this.value);
}

enum E {
  @A(100)
  a,
  b,
  @A(300)
  c,
}
