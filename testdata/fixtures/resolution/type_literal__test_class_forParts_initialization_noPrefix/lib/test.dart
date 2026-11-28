class C {}
void f(bool b) {
  for (C; b; ) {
    break;
  }
}
