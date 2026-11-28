void f(Future<int> future, Future<int> Function() callback) {
  future.catchError(callback);
}
