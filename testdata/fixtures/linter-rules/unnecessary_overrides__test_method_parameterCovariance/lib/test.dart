class A {
  num m(num v) => 7;
}
class C extends A {
  @override
  num m(covariant int v) => super.m(v);
}
