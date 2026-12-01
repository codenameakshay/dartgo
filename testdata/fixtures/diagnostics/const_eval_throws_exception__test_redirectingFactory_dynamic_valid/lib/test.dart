class D<T> {
  const factory D(T x) = D<T>._;
  const D._(Object? x);
}
const dynamic value = 1;
const d = D<int>(value);
