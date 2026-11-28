void f() async {
  await for (int e in a()) {}
}
T a<T>() => throw '';
