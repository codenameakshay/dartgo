void f(void Function<T>(T a)? m, void Function<T>(T a) n) {
  (m ?? n)(1);
}
