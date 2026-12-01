extension type const E._(int i) {
  @deprecated
  static const E oldA = a;
  static const E a = E._(1);
  static const E b = E._(2);
}

void f(E e) {
  switch (e) {
    case E.oldA:
      break;
    case E.b:
  }
}
