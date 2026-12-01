Object? f(Object o) {
  return switch (o) {
    _ => () {
      if (o case var x) return x;
    }(),
  };
}
