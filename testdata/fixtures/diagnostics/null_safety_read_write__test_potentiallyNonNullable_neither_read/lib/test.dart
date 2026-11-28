void f<T>(bool b, T t) {
  T x;
  if (b) x = t;
  x; // 0
}
