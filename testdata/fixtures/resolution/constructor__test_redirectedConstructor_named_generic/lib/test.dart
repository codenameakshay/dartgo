class A<T> implements B<T> {
  A.named();
}

class B<U> {
  factory B() = A<U>.named;
}
