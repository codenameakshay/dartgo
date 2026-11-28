class A extends B {
  A(int x);
}

class B extends A {}

void test_cycle() {
  A(null);
}
