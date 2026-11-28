class A<U> {
  U foo() {}
}

class B<T> extends A<T> {
  foo() {}
}
