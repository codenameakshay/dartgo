Object? f(Object o) {
  return switch (o) {
    (var foo) => foo,
  };
}
