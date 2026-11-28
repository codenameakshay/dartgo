void f(Object? x, int Function() a) {
  (switch (x) {
    _ => a(),
  });
}
