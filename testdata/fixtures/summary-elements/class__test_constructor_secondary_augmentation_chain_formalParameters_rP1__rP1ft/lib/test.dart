class A {
  A.named(void Function(int) p1);
}
augment class A {
  augment A.named(void p1(int a));
}
