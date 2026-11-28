class A {
  int get foo => 0;
}

class B extends A {
  main() {
    super.foo();
  }
}
