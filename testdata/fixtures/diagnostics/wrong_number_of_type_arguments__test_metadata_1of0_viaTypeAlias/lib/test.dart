class A {
  const A();
}

typedef B = A;

@B<int>()
void f() {}
