typedef N = Never;

void f(N x) {
  x[0] ??= 1;
}
