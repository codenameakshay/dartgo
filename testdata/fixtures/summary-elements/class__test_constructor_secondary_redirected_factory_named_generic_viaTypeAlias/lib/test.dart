typedef A<T, U> = C<T, U>;

class B<T, U> {
  factory B() = A<U, T>.named;
  B._();
}

class C<T, U> extends A<U, T> {
  C.named() : super._();
}
