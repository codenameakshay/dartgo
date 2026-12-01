extension type const E._(int i) {
  static const E a = E._(1);
}

void f(E e) {
  switch (e) {}
}
