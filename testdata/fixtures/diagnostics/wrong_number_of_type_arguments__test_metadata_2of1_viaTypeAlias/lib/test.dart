class A {
  const A();
}

typedef B<T> = A;

@B<int, String>()
void f() {}
