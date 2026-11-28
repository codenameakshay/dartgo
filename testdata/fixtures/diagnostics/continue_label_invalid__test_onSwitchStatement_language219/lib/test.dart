// @dart = 2.19
void f(int x) {
  L: switch (x) {
    case 0:
      continue L;
  }
}
