class A(int x) {
  A.named() : this(0);
  this : assert(x > 0), this.named();
}
