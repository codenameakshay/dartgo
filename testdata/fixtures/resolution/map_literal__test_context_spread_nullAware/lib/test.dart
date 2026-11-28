T f<T>(T t) => t;

main() {
  <int, double>{...?f(null)};
}
