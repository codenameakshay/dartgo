void f(Type t) {
  (switch ('type: ${switch (1) {_ => '$t',}}') {
    'type: int' => null,
    _ => null,
  });
}
