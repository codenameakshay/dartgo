class A {
  int get x => 0;
}
class C extends A {
  @override
  int get x => super.x;
}
