class A {
  A({required int n1});
}
class B extends A {
  B({required super.n1});
}
augment class B {
  augment B({required int n1});
}
augment class B {
  augment B({required super.n1});
}
