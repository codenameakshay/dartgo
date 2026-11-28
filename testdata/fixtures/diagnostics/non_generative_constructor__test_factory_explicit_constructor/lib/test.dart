class A {
  factory A.named() => throw 0;
  A.generative();
}
class B extends A {
  B() : super.named();
}
