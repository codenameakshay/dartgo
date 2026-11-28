class A {
  int m(int a, int b) => 0;
}
class C extends A {
  @override
  int m(int a, int b) => super.m(a, b);
}
