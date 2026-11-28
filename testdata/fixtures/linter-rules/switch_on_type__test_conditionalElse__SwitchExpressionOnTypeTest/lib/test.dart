void f(Type t) {
  (switch (1 == 1 ? 'other' : '$t') {
    'type: int' => null,
    _ => null,
  });
}
