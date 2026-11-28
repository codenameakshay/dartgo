class A {
  set s(int v) {}
}
class C extends A {
  @override
  set s(num v) => super.s = v as int;
}
