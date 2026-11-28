final a = 0;

void foo({int? p}) {}

void f() {
  foo(p: 0, p: a);
}
