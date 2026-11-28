void f() {
  for (int i = 0; a(); i++) {}
}
T a<T>() => throw '';
