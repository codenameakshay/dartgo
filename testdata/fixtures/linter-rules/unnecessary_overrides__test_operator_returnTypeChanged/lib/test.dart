class A {
  num operator +(int other) => 0;
}
class C extends A {
  @override
  int operator +(int other) => super + other as int;
}
