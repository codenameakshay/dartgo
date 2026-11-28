void f(C? c) {
  c ??= C();
  c.foo = 1;
  c.bar = 2;
}
class C {
  int foo = 0;
  int bar = 0;
}
