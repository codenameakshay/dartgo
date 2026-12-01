class Foo<T> {
  Foo.bar();
}
void f() {
  new Foo.bar<int>.baz();
}
