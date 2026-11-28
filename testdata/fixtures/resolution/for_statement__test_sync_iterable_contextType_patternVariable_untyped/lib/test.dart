void f() {
  for (var (a) in g()) {}
}

T g<T>() => throw 0;
