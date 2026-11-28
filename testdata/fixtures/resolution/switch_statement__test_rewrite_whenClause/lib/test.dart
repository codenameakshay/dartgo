void f(Object? x, bool Function() a) {
  switch (x) {
    case 0 when a():
      break;
  }
}
