extension type const E._(int i) {
  static const E a = E._(1);
  static const E b = E._(2);
  static const E c = E._(3);
}

void f(E e) {
  switch (e) {
    case E.a:
      break;
    case E.b:
  }
}
