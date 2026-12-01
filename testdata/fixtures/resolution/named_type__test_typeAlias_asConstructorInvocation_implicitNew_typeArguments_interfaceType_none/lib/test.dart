class A<T> {}

typedef X<T> = A<T>;

void f() {
  X<int>();
}
