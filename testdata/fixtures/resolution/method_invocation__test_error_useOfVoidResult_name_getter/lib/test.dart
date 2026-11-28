class C<T>{
  T foo;
  C(this.foo);
}

void f(C<void> c) {
  c.foo();
}
