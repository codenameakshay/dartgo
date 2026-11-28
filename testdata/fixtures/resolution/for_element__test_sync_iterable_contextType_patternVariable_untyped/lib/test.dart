void f() {
  [for (var (a) in g()) a];
}

T g<T>() => throw 0;
