void f(Stream<void> stream, Future<int> Function({Object a}) callback) {
  stream.handleError(callback);
}
