T f<T>() => throw Error();
g(List<int> a) {
  a[0] += f();
}
