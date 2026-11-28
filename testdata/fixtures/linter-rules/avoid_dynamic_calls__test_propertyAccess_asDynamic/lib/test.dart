void f(C c) {
  (c.a as dynamic).foo;
}
class C {
  Object? a;
}
