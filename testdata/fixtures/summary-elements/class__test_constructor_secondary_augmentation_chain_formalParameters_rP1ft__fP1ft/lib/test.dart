class A {
  final void Function(int) p1;
  A(void p1(int a));
}
augment class A {
  augment A(void this.p1(int a));
}
