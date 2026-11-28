T f<T>(T t) => t;

main() {
  <int>[...?f(null)];
}
