class A {
  const A(this.f);
  final int Function(List<int>) f;
}

const a = A((values) {
  var [int x, int y] = values;
  return x + y;
});
