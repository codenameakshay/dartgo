// %before-language-feature: patterns
f(int a) {
  switch (a) {
    case 1:
      g() {}
      g();
      break;
  }
}
