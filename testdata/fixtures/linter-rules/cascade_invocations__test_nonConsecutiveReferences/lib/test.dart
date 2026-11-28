void f(Foo a, Foo, b) {
  a.foo();
  b.foo();
  a.bar;
  b.bar;
}
class Foo {
  int get bar => 5;
  void foo() {}
}
