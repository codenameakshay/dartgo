class A {
  int operator [](int index) => 0;
}

class B extends A {}

void f(B b) {
  b.{
    super[0];
  };
}
