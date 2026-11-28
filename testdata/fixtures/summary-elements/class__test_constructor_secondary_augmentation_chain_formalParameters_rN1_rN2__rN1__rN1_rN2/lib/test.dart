class A {
  A.named({required int n1, required int n2});
}
augment class A {
  augment A.named({required int n1});
}
augment class A {
  augment A.named({required int n1, required int n2});
}
