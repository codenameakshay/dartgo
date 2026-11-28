typedef F = D<T> Function<T>();

class C {
  const C(F f);
}

class D<T> {}

D<T> f<T>() => null;
const x = const C(f);
