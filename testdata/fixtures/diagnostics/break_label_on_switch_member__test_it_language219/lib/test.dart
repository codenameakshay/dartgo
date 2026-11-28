// @dart = 2.19
void f(int x) {
  switch (x) {
    L: case 0:
      break;
    case 1:
      break L;
  }
}
