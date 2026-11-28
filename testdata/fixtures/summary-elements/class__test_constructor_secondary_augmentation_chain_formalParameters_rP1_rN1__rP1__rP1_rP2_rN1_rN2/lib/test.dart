class A {
  A.named(int p1, {required int n1});
}
augment class A {
  augment A.named(int p1);
}
augment class A {
  augment A.named(int p1, int p2, {required int n1, required int n2});
}
