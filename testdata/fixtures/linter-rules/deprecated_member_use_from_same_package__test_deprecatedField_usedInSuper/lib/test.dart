class A {
  @deprecated
  int f = 0;
}

class B extends A {
  int get g => super.f;
}
