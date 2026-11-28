enum E {
  v;
  const E.named();
  const E() : this.named(), super();
}
