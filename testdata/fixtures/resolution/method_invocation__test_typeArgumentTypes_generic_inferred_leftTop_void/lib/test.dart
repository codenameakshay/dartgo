void foo<T extends Object>(List<T?> value) {}

void f(List<void> o) {
  foo(o);
}
