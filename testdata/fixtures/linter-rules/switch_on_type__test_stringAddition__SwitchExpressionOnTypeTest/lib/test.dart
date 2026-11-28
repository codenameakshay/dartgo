void f(Type t) {
  (switch ('type: ' + t.toString()) {
    'type: int' => null,
    _ => null,
  });
}
