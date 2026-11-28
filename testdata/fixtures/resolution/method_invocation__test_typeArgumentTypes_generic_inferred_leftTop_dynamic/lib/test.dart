void foo<T extends Object>(T? value) {}

void f(dynamic o) {
  foo(o);
}
