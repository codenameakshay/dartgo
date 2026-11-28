void f(Type t) {
  (switch ('type: ${'inner string $t'}') {
    'type: int' => null,
    _ => null,
  });
}
