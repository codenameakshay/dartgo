void foo<T, U>(T a, U b) {}

void bar() {
  foo.call<int>;
}
