class A {
  int get foo => 0;
}

void f(int foo) {
  A(:foo) = A();
}
