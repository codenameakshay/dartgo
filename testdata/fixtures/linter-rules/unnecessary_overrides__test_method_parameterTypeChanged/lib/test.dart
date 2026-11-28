class A {
  num m(int v) => 0;
}
class C extends A {
  @override
  num m(num v) => super.m(v as int);
}
