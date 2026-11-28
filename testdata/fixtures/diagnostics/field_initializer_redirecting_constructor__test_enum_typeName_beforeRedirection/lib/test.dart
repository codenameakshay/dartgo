enum E {
  v;
  final int x;
  const E.named() : x = 0;
  const E() : x = 42, this.named();
}
