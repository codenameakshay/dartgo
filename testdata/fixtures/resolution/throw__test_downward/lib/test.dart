void f() {
  throw a();
}
T a<T>() => throw '';
