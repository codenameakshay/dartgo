class A {
  const A.named(int p);
}
class B extends A {
  const B() : super.named();
}
