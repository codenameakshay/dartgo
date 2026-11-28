class A {
  A(int p1);
}
class B extends A {
  B(super.p1);
}
augment class B {
  augment B(int p1);
}
augment class B {
  augment B(super.p1);
}
