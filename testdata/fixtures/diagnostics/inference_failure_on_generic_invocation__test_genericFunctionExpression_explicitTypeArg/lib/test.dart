void f(void Function<T>()? m, void Function<T>() n) {
  (m ?? n)<int>();
}
