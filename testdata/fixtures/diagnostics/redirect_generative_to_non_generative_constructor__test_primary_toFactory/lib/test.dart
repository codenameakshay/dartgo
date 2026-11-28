class A() {
  this : this.x();
  factory A.x() => throw 0;
}
