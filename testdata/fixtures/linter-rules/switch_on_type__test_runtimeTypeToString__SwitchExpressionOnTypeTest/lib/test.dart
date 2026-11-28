void f(num n) {
  (switch (n.runtimeType.toString()) {
    'int' => null,
    _ => null,
  });
}
