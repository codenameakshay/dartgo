void f() async {
  <int>{await for (int e in a()) e};
}

T a<T>() => throw '';
