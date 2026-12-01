// %before-language-feature: patterns
void f(int x) {
  L: switch (x) {
    case 0:
      continue L;
  }
}
