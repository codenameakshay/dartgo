class C<T> extends D<int, T> {
  var v;
}

abstract class D<U, V> {
  Map<V, U> get v;
}
