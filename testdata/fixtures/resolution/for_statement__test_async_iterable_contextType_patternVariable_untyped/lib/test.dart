void f() async {
  await for (var (a) in g()) {
    a;
  }
}

T g<T>() => throw 0;
