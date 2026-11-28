class C<T, U> {
  factory C() = D<U, T>;
  C._();
}

class D<T, U> extends C<U, T> {
  D() : super._();
}
