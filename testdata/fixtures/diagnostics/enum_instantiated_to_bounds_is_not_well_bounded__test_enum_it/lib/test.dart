typedef A<X> = X Function(X);

enum E<T extends A<T>, U> {
  v<Never, int>()
}
