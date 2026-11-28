void f() {
  <int>[for (int i = 0; a(); i++) i];
}

T a<T>() => throw '';
