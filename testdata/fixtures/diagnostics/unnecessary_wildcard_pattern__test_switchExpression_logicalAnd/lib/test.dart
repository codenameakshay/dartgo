void f(Object? x) {
  (switch (x) {
    0 && _ => 0,
    _ => 1,
  });
}
