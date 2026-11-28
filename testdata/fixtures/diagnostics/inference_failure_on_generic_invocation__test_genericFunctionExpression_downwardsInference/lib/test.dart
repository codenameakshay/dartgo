int f(T Function<T>()? m, T Function<T>() n) {
  return (m ?? n)();
}
