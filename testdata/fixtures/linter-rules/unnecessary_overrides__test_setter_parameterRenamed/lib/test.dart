class A {
  set s(num v) {}
}
class C extends A {
  @override
  set s(num v2) => super.s = v2 as int;
}
