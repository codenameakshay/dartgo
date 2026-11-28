void foo(int a, {required bool b}) {}

void f() {
  foo(0, b: true);
}
