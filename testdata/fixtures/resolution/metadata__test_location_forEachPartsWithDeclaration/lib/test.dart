const foo = 42;
void f() {
  for (@foo var x = 0;;) {
    x;
    break;
  }
}
