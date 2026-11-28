class A {
  int get f => 0;
}

class B extends A {
  B() : assert(f != 0);
}
