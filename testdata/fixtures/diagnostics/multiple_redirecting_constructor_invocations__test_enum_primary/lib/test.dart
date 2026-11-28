enum E() {
  v;
  const E.foo() : this();
  const E.bar() : this();
  this : this.foo(), this.bar();
}
