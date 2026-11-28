void f() {
  <int>{for (int e in a()) e};
}

T a<T>() => throw '';
