T f<T>() => throw '$T';
g({int? named}) {}
main() {
  g(f());
}
