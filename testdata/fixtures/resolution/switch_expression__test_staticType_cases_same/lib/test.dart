void f(Object? x) {
  (switch (x) {
    true => 0,
    _ => 1,
  });
}
