void f(Future<int> future, Future<int> Function(String) callback) {
  future.catchError(callback);
}
