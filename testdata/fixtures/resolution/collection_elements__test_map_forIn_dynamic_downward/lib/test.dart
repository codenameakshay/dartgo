void f() {
  <int, int>{for (var e in a()) e : e};
}

T a<T>() => throw '';
