const a = 42;
void f() {
  for (@a var (a) = (0); a <= 2; a++) {
    a;
  }
}
