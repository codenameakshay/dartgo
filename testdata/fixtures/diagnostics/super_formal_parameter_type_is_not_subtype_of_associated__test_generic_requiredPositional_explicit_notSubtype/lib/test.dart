class A<T> {
  A(T a);
}

class B extends A<int> {
  B(num super.a);
}
