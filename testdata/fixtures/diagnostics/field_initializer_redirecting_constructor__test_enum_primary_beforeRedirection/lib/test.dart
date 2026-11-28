enum E() {
  v;
  final int x;
  const E.named() : this();
  this : x = 0, this.named();
}
