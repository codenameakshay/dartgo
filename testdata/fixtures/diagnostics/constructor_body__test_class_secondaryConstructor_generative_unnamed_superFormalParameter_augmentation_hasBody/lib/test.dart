class A {
  A(int x);
}
class B extends A {
  B(super.x);
  augment B(int x) {}
}
