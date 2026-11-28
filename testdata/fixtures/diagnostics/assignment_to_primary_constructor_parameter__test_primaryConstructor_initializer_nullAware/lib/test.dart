class A(int? x) {
  int y;
  this : y = x ??= 0;
}
