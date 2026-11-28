enum E() {
  v;
  final int x;
  const E.named() : this();
  this : this.named(), x = 0;
}
