class A<X> {
  Func<X> m1() => (X x) => x;
}
typedef Func<X> = X Function(X);
