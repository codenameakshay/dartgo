class A {
  num m({int v = 0}) => 7;
}
class C extends A {
  @override
  num m({int v = 10}) => super.m(v: v);
}
