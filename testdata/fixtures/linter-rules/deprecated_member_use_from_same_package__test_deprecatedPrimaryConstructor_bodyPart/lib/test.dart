class A(var int x) {
  @deprecated
  this;
}

void f() {
  var a = A(1);
}
