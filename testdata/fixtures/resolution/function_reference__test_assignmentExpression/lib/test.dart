late void Function<T>(T) g;
void Function(int) foo(void Function<T>(T) f) {
  return g = f;
}
