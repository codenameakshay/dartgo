class A {
  num m(int v) => 0;
}
class C extends A {
  @override
  int m(int v) => super.m(v) as int;
}
