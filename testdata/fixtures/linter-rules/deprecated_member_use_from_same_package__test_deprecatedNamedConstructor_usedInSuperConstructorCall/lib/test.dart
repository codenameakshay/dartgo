class A {
  @deprecated
  A.named();
}
class B extends A {
  B() : super.named();
}
