class A {
  int m({int a = 0, int b = 0}) => 0;
}
class C extends A {
  @override
  int m({int a = 0, int b = 0}) => super.m(a: a, b: b);
}
