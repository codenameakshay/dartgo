class A {
  A({required int n1});
}
class B extends A {
  B({required n1});
  augment B({required super.n1});
}
