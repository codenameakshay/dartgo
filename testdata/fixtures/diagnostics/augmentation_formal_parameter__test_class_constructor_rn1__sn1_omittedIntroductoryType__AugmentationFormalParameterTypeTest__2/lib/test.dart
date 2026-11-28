class A {
  A({int? n1});
}
class B extends A {
  B({n1});
  augment B({super.n1});
}
