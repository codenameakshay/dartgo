extension type const E(int i) {
  static const E a = E(1);
  static const E b = E(2);
}

void f(E e) {
  switch (e) {
    case E.a:
  }
}
