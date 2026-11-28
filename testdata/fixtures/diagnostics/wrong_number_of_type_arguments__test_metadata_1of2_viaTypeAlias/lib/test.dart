class A {
  const A();
}

typedef B<T, U> = A;

@B<int>()
void f() {}
