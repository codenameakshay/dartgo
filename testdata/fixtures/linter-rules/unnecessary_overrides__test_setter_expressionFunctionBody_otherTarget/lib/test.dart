class A {
  set x(int value) {}
}
class C extends A {
  final a = A();
  @override
  set x(int value) => a.x = value;
}
