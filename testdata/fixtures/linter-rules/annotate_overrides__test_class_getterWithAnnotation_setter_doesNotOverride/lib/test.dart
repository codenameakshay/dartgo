class A {
  int get x => 4;
}

class B extends A {
  @override
  int get x => 5;

  set x(int _) {}
}
