class A {
  static const int foo = 42;
}

typedef B = A;

@B.foo
void f() {}
