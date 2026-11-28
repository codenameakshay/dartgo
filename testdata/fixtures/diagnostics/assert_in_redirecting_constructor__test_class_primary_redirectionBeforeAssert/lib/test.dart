class A(int x) {
  A.named() : this(0);
  this : this.named(), assert(x > 0);
}
