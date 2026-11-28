class A {
  num m(int v) => 7;
}
class C extends A {
  @override
  num m(int v2) => super.m(v2);
}
