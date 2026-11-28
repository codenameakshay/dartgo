class C<T> {}
int f() {
  return switch (C<int>) {
    _ => 0,
  };
}
