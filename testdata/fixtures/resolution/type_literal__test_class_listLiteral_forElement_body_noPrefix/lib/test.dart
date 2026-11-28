class C {}
List<Object> f() {
  return [for (var _ in [0]) C];
}
