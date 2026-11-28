class A() {
  int x;
  A.named() : this();
  this : this.named(), x = 0;
}
