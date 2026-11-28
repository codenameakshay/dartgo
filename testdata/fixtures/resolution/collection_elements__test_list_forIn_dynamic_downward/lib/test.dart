void f() {
  <int>[for (var e in a()) e];
}

T a<T>() => throw '';
