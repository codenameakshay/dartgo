class A {
  A(int p1);
}
class B extends A {
  final int p1;
  B(this.p1) : super(0);
}
augment class B {
  augment B(int p1);
}
augment class B {
  augment B(super.p1);
}
