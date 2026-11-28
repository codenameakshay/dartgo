enum E {
  v;
  final int x = 0;
  const E();
  factory E._(this.x) => throw 0;
}

void f() {
  E._(0);
}
