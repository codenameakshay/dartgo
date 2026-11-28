class A {
  A.named();
}

typedef B<T> = T;

void f() {
  new B<A>.named();
}
