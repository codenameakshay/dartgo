Iterable<int> f() sync* {
  yield* g();
}

Iterable<String> g() => throw 0;
