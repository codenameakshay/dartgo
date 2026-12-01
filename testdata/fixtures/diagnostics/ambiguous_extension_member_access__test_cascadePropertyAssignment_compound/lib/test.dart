class C {}

extension E1 on C {
  int get foo => 0;
  set foo(int value) {}
}

extension E2 on C {
  int get foo => 0;
  set foo(int value) {}
}

void f(C x) {
  x..foo += 1;
}
