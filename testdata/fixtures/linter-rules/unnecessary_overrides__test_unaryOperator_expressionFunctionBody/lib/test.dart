class A {
  A operator ~() => A();
}
class C extends A {
  @override
  A operator ~() => ~super;
}
