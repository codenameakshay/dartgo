class A {
  A([int? p1]);
}
class B extends A {
  B([super.p1]);
  augment B([int? p2]);
}
