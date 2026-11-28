final a = 0;

void foo(int a, {int? b}) {}

void f() {
  foo(b: 0, a);
}
