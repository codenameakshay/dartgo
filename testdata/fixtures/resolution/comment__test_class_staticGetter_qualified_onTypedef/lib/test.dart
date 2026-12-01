class A {
  static int get foo => 0;
}

typedef B = A;

/// [B.foo]
void f() {}
