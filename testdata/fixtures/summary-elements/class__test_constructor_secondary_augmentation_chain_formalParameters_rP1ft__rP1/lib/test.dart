class A {
  A.named(void p1(int a));
}
augment class A {
  augment A.named(void Function(int) p1);
}
