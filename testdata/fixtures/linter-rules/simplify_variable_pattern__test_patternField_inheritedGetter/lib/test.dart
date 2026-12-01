class A {
  int get x => 0;
}
class B extends A {}

void f(Object o) {
  if (o case B(x:var x)) {}
}
