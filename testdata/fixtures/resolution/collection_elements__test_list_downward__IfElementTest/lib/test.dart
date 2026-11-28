void f() {
  <int>[if (a()) 1];
}

T a<T>() => throw '';
