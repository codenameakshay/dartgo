void f() async {
  <int, int>{await for (var e in a()) e : e};
}

T a<T>() => throw '';
