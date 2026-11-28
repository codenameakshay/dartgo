class C<T, U> extends D<U, int> {
  void f(int x, g) {}
}

abstract class D<V, W> {
  void f(int x, W g(V s));
}
