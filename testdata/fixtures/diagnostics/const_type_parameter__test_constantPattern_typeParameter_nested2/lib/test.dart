void f<T>(Object? x) {
  if (x case const (List<T>)) {}
}
