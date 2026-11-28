typedef F<T> = D<T, U> Function<U>();

class C<V> {
  const C(F<V> f);
}

class D<T, U> {}

D<int, U> f<U>() => null;
const x = const C(f);
