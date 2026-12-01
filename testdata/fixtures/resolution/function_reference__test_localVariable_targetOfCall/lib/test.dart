void f(T Function<T>(T) identity) {
  identity<int>.call(0);
}
