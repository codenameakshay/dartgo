void foo<T>(T a) {}

void bar() {
  foo<int>.call;
}
