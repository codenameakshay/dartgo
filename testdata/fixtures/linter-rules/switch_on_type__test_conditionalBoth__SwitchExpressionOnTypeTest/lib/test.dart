void f(Type t) {
  (switch (1 == 1 ? t : '$t') {
    'type: int' => null,
    _ => null,
  });
}
