class A {
  num get g => 0;
}
class C extends A {
  @override
  int get g => super.g as int;
}
