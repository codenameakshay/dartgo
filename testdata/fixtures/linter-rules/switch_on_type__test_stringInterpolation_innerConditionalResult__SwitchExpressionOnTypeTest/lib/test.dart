void f(Type t) {
  (switch ('type: ${1 == 1 ? '$t' : 'other'}') {
    'type: int' => null,
    _ => null,
  });
}
