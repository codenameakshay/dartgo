class A {
  int call() => 0;
}

class B extends A {}

void f(B b) {
  b.{
    super();
  };
}
