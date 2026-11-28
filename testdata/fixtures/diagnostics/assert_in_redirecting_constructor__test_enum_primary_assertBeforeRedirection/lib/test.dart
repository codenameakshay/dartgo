enum E(int x) {
  v(0);
  const E.named() : this(0);
  this : assert(x > -1), this.named();
}
