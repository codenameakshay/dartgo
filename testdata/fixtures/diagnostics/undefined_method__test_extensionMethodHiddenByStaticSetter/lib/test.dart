class C {
  void f() {
    foo();
  }
  static set foo(int x) {}
}

extension E on C {
  int foo() => 1;
}

