void f() {
  [for (var (int a) in g()) a];
}

T g<T>() => throw 0;
