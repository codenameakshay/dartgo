void f(Object? x) {
  (switch (x) {
    <int>[var a || var a] when a > 0 => a,
    _ => 0,
  });
}
