class C<T> {
  const factory C() = C<C<T>>;
}
main() {
  const C<int>();
}
