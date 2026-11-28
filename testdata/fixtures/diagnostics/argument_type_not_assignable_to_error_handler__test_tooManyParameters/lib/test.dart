void f(Future<int> future, Future<int> Function(int, int, int) callback) {
  future.catchError(callback);
}
