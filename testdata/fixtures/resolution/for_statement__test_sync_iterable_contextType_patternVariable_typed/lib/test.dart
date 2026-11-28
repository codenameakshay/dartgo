void f() {
  for (var (int a) in g()) {}
}

T g<T>() => throw 0;
