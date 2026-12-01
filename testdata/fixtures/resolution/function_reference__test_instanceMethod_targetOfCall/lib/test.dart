class C {
  T identity<T>(T value) => value;
}
void f(C c) {
  c.identity<int>.call(0);
}
