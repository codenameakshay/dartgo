class A {
  int operator -() => 0;
}

class B extends A {}

void f(B b) {
  b.{
    -super;
  };
}
