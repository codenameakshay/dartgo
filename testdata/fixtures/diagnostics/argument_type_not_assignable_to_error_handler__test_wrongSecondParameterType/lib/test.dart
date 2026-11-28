void f(Future<int> future, Future<int> Function(Object, String) callback) {
  future.catchError(callback);
}
