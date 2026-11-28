class C<T, U> {
  factory C() = D<U, T>.named;
  C._();
}

class D<T, U> extends C<U, T> {
  D.named() : super._();
}
