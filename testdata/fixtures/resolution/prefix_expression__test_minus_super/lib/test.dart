class A {
  int operator -() => 1;
}

class B extends A {
  int f() => -super;
}
