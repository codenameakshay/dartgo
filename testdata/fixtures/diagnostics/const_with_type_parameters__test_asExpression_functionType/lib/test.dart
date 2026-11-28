void f<T>(T a) {}
void g() {
  const [f as void Function<T>(T, [int])];
}
