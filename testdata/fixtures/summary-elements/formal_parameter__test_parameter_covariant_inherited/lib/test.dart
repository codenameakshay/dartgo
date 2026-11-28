class A<T> {
  void f(covariant T t) {}
}

class B<T> extends A<T> {
  void f(T t) {}
}
