void f() async {
  await for (var e in a()) {}
}
T a<T>() => throw '';
