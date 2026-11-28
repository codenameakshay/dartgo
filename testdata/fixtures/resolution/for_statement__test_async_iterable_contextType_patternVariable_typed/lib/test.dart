void f() async {
  await for (var (int a) in g()) {
    a;
  }
}

T g<T>() => throw 0;
