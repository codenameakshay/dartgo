void f(Object? x) {
  (switch (x) {
    int a when a > 0 => a,
    _ => a,
  });
}
