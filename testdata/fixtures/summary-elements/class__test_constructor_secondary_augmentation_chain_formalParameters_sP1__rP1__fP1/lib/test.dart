class A {
  A(int p1);
}
class B extends A {
  final int p1;
  B(super.p1);
}
augment class B {
  augment B(int p1);
}
augment class B {
  augment B(this.p1);
}
