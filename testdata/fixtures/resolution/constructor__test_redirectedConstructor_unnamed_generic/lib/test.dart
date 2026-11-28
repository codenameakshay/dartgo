class A<T> implements B<T> {
  A();
}

class B<U> {
  factory B.named() = A<U>;
}
