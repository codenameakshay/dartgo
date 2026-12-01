class B {
  B(int x);
}
class A(super.x) extends B {}
augment class A {
  augment A(int x) {}
}
