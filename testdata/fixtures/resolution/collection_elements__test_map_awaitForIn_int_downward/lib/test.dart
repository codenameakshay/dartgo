void f() async {
  <int, int>{await for (int e in a()) e : e};
}

T a<T>() => throw '';
