class A {}

typedef B<T> = T;

void f() {
  new B<A>();
}
