void f() {
  ({1, 2, 3}) + {4};
}

extension<T> on Set<T> {
  Set<T> operator +(Set<T> other) => {...this, ...other};
}
