void f(Object value) {
  if (value is T Function<T>(T)) {
    value<int>;
  }
}
