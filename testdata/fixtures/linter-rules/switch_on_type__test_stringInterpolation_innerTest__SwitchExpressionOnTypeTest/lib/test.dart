void f(Type t) {
  (switch ('type: ${t == int ? 'int' : '$t'}') {
    'type: int' => null,
    _ => null,
  });
}
