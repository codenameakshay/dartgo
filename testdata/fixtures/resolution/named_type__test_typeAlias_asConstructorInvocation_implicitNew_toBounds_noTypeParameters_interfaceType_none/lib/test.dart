class A<T> {}

typedef X = A<int>;

void f() {
  X();
}
