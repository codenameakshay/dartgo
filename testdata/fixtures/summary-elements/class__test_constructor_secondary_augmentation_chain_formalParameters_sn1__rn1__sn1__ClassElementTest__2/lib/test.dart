class A {
  A({int n1 = 0});
}
class B extends A {
  B({super.n1});
}
augment class B {
  augment B({int n1});
}
augment class B {
  augment B({super.n1});
}
