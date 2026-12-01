class C {
  T call<T>(T value) => value;
}
C makeCallable() => C();

var f = makeCallable()<int>;
