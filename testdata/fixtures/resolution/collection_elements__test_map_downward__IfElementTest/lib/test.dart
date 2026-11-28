void f() {
  <String, int>{if (a()) 'a' : 1};
}

T a<T>() => throw '';
