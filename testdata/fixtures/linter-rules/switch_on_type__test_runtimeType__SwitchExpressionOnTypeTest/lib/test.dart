void f(num i) {
  (switch (i.runtimeType) {
    const (int) => null,
    const (double) => null,
    _ => null,
  });
}
