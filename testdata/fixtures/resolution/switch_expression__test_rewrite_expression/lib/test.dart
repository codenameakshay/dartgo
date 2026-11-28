void f(int Function() a) {
  (switch (a()) {
    _ => 0,
  });
}
