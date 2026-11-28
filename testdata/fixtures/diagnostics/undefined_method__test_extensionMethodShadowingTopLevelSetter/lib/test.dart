class C {
  void f() {
    foo();
  }
}

extension E on C {
  int foo() => 1;
}

set foo(int x) {}
