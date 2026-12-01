class A {
  const A(this.f);
  final int Function(List<List<int>>) f;
}

const a = A((values) {
  for (var [int x, int y] in values) {
    return x + y;
  }
  return 0;
});
