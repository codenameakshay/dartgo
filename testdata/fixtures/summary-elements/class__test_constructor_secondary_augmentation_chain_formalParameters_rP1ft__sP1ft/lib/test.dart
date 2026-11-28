class A {
  A(void p1(int a));
}
class B extends A {
  B(void p1(int a));
}
augment class B {
  augment B(void super.p1(int a));
}
