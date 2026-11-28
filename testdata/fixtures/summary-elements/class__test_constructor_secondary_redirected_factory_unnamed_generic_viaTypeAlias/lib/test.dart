typedef A<T, U> = C<T, U>;

class B<T, U> {
  factory B() = A<U, T>;
  B_();
}

class C<T, U> extends B<U, T> {
  C() : super._();
}
