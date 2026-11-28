Stream<int> f() async* {
  yield* g();
}

Stream<String> g() => throw 0;
