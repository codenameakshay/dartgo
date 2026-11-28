class A {
  int x = 0;
  A.named() {}
  A() : this.named(), x = 42;
}
