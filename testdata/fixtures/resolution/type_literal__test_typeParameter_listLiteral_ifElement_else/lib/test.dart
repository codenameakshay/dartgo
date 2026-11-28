class C<T> {
  List<Object> f(bool b) {
    return [if (b) int else T];
  }
}
