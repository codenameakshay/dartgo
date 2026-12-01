class A {
  int get x => 0;
  set x(String _) {}
}

void f(A a) {
  ++a.x;
  --a.x;
}
