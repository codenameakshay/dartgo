enum E {
  v(42);
  const E(int x) : this.name(), assert(x > 0);
  const E.name();
}
