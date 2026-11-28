class A {
  num m(int v) => 7;
}
class C extends A {
  @override
  num m(int v, [int v2 = 1]) => super.m(v);
}
