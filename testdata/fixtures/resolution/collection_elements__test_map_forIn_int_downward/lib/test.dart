void f() {
  <int, int>{for (int e in a()) e : e};
}

T a<T>() => throw '';
