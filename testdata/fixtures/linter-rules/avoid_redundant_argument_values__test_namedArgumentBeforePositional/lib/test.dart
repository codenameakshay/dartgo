void foo(int a, int b, {bool c = true}) {}

void f() {
  foo(0, c: true, 1);
}
