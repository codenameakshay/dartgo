typedef A<T> = T;
typedef B<T> = A<T>;

void f() {
  new B();
}
