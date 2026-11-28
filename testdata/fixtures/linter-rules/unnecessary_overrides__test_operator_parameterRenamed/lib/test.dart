class A {
  num operator +(int other) => 7;
}
class C extends A {
  @override
  num operator +(int other2) => super + other2;
}
