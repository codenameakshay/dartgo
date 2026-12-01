Object? f(Object o) {
  return switch (o) {
    int() && var foo => foo,
    _ => 0,
  };
}
