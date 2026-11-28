void f<X extends num, Y extends X>(Y y) {
  if (y is int) {
    y.isEven;
  }
}
