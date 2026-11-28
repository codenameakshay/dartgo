class A {
  A.named(int p1, int p2);
}
augment class A {
  augment A.named(int p2, int p1);
}
