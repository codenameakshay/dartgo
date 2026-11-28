class A {
  int get x => 7;
}
class C extends A {
  final a = A();
  @override
  int get x => a.x;
}
