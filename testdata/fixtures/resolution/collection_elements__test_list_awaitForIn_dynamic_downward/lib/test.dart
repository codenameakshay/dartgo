void f() async {
  <int>[await for (var e in a()) e];
}

T a<T>() => throw '';
