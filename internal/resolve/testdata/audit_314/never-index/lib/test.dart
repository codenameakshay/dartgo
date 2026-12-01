typedef N = Never;
void f(N n) {
  n[0] ??= 1;
}
