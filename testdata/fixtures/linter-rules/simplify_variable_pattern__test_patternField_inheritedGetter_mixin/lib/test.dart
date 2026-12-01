mixin M {
  int get x => 0;
}
class C with M {}

void f(Object o) {
  if (o case C(x:var x)) {}
}
