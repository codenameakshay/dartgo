int f(Object? x) {
  return switch (x) {
    Unresolved() => 0,
    _ => -1,
  };
}
