T f<T>() => throw Error();
g(int a) {
  a.clamp(f(), f());
}
