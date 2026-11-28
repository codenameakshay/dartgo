void f(Type t) {
  (switch ('type: $t') {
    'type: int' => null,
    _ => null,
  });
}
