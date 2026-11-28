enum E(int x) {
  v(0);
  const E.named() : this(0);
  this : this.named(), assert(x > -1);
}
