class C {
  T foo<T>(T value) => value;
}

void f(C? c) {
  c?.foo<int>;
}
