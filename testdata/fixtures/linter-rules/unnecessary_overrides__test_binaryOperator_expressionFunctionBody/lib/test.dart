class A {
  int operator +(int other) => 0;
}
class C extends A {
  @override
  int operator +(int other) => super + other;
}
