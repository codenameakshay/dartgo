void f(Type t) {
  (switch ('' + '$t') {
    'type: int' => null,
    _ => null,
  });
}
