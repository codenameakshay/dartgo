class A {
  final int p1;
  A(int p1);
}
augment class A {
  augment A(this.p1);
}
augment class A {
  augment A(int p1);
}
