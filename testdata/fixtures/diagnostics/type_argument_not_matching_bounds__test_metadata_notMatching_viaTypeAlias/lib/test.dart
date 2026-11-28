class A<T> {
  const A();
}

typedef B<T extends num> = A<T>;

@B<String>()
void f() {}
